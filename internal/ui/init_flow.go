// Package ui — init flow orchestrator.
// This file ties together all the TUI components (provider picker, folder picker,
// authentication, and activation setup) into a single interactive flow.
// It is the main entry point for the "bwenv init" command.
//
// It requires an explicit item scope, previews variable names, records local
// project approval, and displays the shell setup needed to load those variables.
package ui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/s1ks1/bwenv/v3/internal/activation"
	"github.com/s1ks1/bwenv/v3/internal/activation/direnv"
	_ "github.com/s1ks1/bwenv/v3/internal/activation/shell"
	"github.com/s1ks1/bwenv/v3/internal/appearance"
	"github.com/s1ks1/bwenv/v3/internal/config"
	"github.com/s1ks1/bwenv/v3/internal/export"
	"github.com/s1ks1/bwenv/v3/internal/project"
	"github.com/s1ks1/bwenv/v3/internal/provider"
	"github.com/s1ks1/bwenv/v3/internal/shell"
)

// RunInitFlow executes the full interactive initialization process for the
// given activation backend. The saved default is used for new projects;
// existing project metadata and explicit --activation take precedence.
// Provider/folder/item selection and preview complete before project metadata,
// backend artifacts, local approval and shell integration are installed.
//
// Returns an error if any step fails or if the user cancels.
func RunInitFlow(version string, activationMode string) error {
	ctx := context.Background()
	const totalSteps = 7

	PrintBanner(version)
	userCfg, err := config.Load()
	if err != nil {
		return err
	}
	previous, _ := project.Load(".")
	if activationMode == "" {
		activationMode = userCfg.ActivationMode
		if cfg, err := project.Load("."); err == nil {
			activationMode = cfg.Activation.Mode
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}

	activator, err := activation.Get(activationMode)
	if err != nil {
		return err
	}
	activationMode = activator.Name()
	if shell.CurrentName() == "powershell" && activationMode != "shell" {
		return fmt.Errorf("PowerShell uses native activation; run bwenv init --activation shell")
	}
	if !activator.Available() {
		return fmt.Errorf("%s is not installed; install it or select --activation shell", activationMode)
	}
	if config.Detailed() {
		PrintInfo("Activation: " + activationMode + " · change with bwenv config or --activation")
	}
	if activationMode == "shell" && config.Detailed() {
		PrintInfo("Native shell hook (experimental): no direnv or mise required.")
	}

	// -- Step 1: Gather all registered providers --
	allProviders := provider.All()
	if len(allProviders) == 0 {
		return fmt.Errorf("no secret providers are registered — this is a bug in bwenv")
	}

	available := provider.Available()
	if len(available) == 0 {
		printNoProvidersHelp(allProviders)
		return fmt.Errorf("no supported password manager CLI tools found on this system")
	}

	// -- Step 2: Provider selection --
	var chosenProvider provider.Provider

	if len(available) == 1 {
		chosenProvider = available[0]
		printSetupStep(1, totalSteps, "Provider: "+chosenProvider.Name())
	} else {
		printSetupStep(1, totalSteps, "Select a secret provider")

		pickerModel := NewProviderPicker(allProviders)
		for i, p := range allProviders {
			if p.Slug() == previous.Provider && p.IsAvailable() {
				pickerModel.cursor = i
				break
			}
		}
		program := tea.NewProgram(pickerModel)

		finalModel, err := program.Run()
		if err != nil {
			return fmt.Errorf("provider picker failed: %w", err)
		}

		result := finalModel.(ProviderPickerModel)
		if result.Cancelled() {
			printCancelled()
			return ErrCancelled
		}

		chosenProvider = result.Chosen()
		if chosenProvider == nil {
			return fmt.Errorf("no provider was selected")
		}

		printSetupDetail(fmt.Sprintf("Selected: %s", chosenProvider.Name()))
	}

	authProvider, err := provider.AsAuthenticator(chosenProvider)
	if err != nil {
		return fmt.Errorf("provider %s is not usable: %w", chosenProvider.Name(), err)
	}
	folderLister, err := provider.AsFolderLister(chosenProvider)
	if err != nil {
		return fmt.Errorf("provider %s is not usable: %w", chosenProvider.Name(), err)
	}
	fetcher, err := provider.AsSecretFetcher(chosenProvider)
	if err != nil {
		return fmt.Errorf("provider %s is not usable: %w", chosenProvider.Name(), err)
	}

	// -- Step 3: Authenticate with the provider --
	printSetupStep(2, totalSteps, "Connecting to "+chosenProvider.Name()+"…")

	session, err := authProvider.Authenticate(ctx)
	if err != nil {
		return fmt.Errorf("authentication failed: %w", err)
	}

	printSetupDetail("Vault unlocked")

	// -- Step 4: Fetch the folder list --
	printSetupStep(3, totalSteps, "Loading folders…")

	folders, err := folderLister.ListFolders(ctx, session)
	if err != nil {
		return fmt.Errorf("failed to list folders: %w", err)
	}

	if len(folders) == 0 {
		return fmt.Errorf("no folders found in your %s account — create one first", chosenProvider.Name())
	}

	printSetupDetail(fmt.Sprintf("Found %d folder(s)", len(folders)))

	// -- Step 5: Folder selection via interactive TUI --
	printSetupStep(4, totalSteps, "Select a folder")

	folderModel := NewFolderPicker(folders, chosenProvider.Name())
	if previous.Provider == chosenProvider.Slug() {
		for i, folder := range folders {
			if folder.ID == previous.Project.FolderID {
				folderModel.cursor = i
				folderModel.offset = max(0, i-maxVisibleFolders+1)
				break
			}
		}
	}
	folderProgram := tea.NewProgram(folderModel)

	finalFolderModel, err := folderProgram.Run()
	if err != nil {
		return fmt.Errorf("folder picker failed: %w", err)
	}

	folderResult := finalFolderModel.(FolderPickerModel)
	if folderResult.Cancelled() {
		printCancelled()
		return ErrCancelled
	}

	chosenFolder := folderResult.Chosen()
	if chosenFolder == nil {
		return fmt.Errorf("no folder was selected")
	}

	printSetupDetail(fmt.Sprintf("Selected: %s", chosenFolder.Name))

	// -- Step 6: Pick specific items within the folder --
	printSetupStep(5, totalSteps, "Select items")

	var itemIDs []string
	var itemNames []string

	items, listErr := folderLister.ListItems(ctx, session, *chosenFolder)
	if listErr != nil {
		return fmt.Errorf("could not list items: %w; no project changes saved", listErr)
	}
	if len(items) == 0 {
		return fmt.Errorf("no items found in this folder; choose a folder containing secrets")
	}
	secretPicker := NewSecretPicker(items, chosenProvider.Name(), chosenFolder.Name)
	// Reuse explicit selections only when the provider and folder still match.
	if old, err := project.Load("."); err == nil && old.Provider == chosenProvider.Slug() && old.Project.FolderID == chosenFolder.ID {
		for _, id := range old.Project.Items {
			secretPicker.selected[id] = true
		}
		secretPicker.wholeFolder = len(old.Project.Items) == 0
	}
	secretProgram := tea.NewProgram(secretPicker)
	finalSecretModel, err := secretProgram.Run()
	if err != nil {
		return fmt.Errorf("item picker failed: %w; no project changes saved", err)
	}
	secretResult := finalSecretModel.(SecretPickerModel)
	if secretResult.Cancelled() {
		printCancelled()
		return ErrCancelled
	}
	if !secretResult.WholeFolder() {
		chosenItems := secretResult.Selected()
		if len(chosenItems) == 0 {
			return fmt.Errorf("no items selected; no project changes saved")
		}
		for _, item := range chosenItems {
			itemIDs = append(itemIDs, item.ID)
			itemNames = append(itemNames, item.Name)
		}
	}

	// -- Step 7: Preview secrets (show variable names, not values) --
	printSetupStep(6, totalSteps, "Checking variable names…")

	var varNames []string
	if len(itemIDs) > 0 {
		varNames, err = export.PreviewSecretsByIDs(ctx, fetcher, session, *chosenFolder, itemIDs)
	} else {
		varNames, err = export.PreviewSecrets(ctx, fetcher, session, *chosenFolder)
	}
	if err != nil {
		return fmt.Errorf("could not preview secrets: %w; no project changes saved", err)
	}
	if len(varNames) == 0 {
		return fmt.Errorf("no environment variables found in the selection; add named custom fields first")
	}
	printVariablePreview(varNames)

	// -- Step 8: Generate the .envrc file --
	printSetupStep(7, totalSteps, "Configuring "+activationMode+" activation…")

	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("could not determine current directory: %w", err)
	}

	err = activator.Install(activation.Config{
		ProviderSlug: chosenProvider.Slug(),
		FolderName:   chosenFolder.Name,
		FolderID:     chosenFolder.ID,
		Version:      version,
		ItemIDs:      itemIDs,
		ItemNames:    itemNames,
	})
	if err != nil {
		return fmt.Errorf("failed to configure %s activation: %w", activationMode, err)
	}

	printSetupDetail(activationMode + " activation configured")

	// -- Step 8: Approve the activation artifact so secrets load automatically --
	// When the user's prompt returns, the backend hook will load it silently.
	if err := activator.Approve(); err != nil {
		return fmt.Errorf("configuration saved, but activation approval failed: %w; run bwenv allow after fixing it", err)
	}

	// -- Step 9: Shell integration --
	// Install DIRENV_LOG_FORMAT="" (silence direnv) and the bwenv() shell
	// wrapper function into the user's shell RC file. The wrapper enables
	// commands like "bwenv allow", "bwenv disallow", "bwenv remove" to
	// modify the current shell's environment directly.

	rcFile := ""
	rcModified := false
	if activationMode == "shell" {
		if rc, err := shell.DetectRC(); err == nil {
			rcFile = shell.ShortenHomePath(rc)
			rcModified = true
		}
	}

	// 9a: Silence direnv globally (unless user wants direnv output). This is
	// direnv-specific; other backends have no equivalent noise.
	if activationMode == "direnv" && !userCfg.ShowDirenvOutput {
		silenceModified, silenceRC, silenceErr := direnv.SilenceGlobally()
		if silenceErr != nil {
			PrintInfo("Could not configure global direnv silence: " + silenceErr.Error())
		} else if silenceModified {
			printSetupDetail(fmt.Sprintf("Silenced direnv output in %s", silenceRC))
			rcFile = silenceRC
			rcModified = true
		}
	} else if activationMode == "direnv" {
		PrintInfo("Direnv output is visible (configured via 'bwenv config')")
	}

	// 9b: Install the bwenv shell wrapper function.
	wrapperModified, wrapperRC, wrapperErr := shell.InstallWrapper()
	if wrapperErr != nil {
		return fmt.Errorf("configuration saved, but shell integration failed: %w; run bwenv init again after fixing it", wrapperErr)
	} else if wrapperModified {
		printSetupDetail(fmt.Sprintf("Installed bwenv shell wrapper in %s", wrapperRC))
		rcFile = wrapperRC
		rcModified = true
	}

	// -- Done! Show the final success summary --
	fmt.Println()
	printSuccessSummary(chosenProvider, chosenFolder, itemNames, cwd, varNames, rcModified, rcFile, activationMode)

	return nil
}

var ErrCancelled = errors.New("cancelled")

// printCancelled shows a clean cancellation message and exits.
func printCancelled() {
	fmt.Println()
	PrintWarning("Cancelled — no changes were made")
}

// printVariablePreview shows a compact, styled list of variable names that
// will be loaded from the chosen folder. Values are never shown.
func printVariablePreview(varNames []string) {
	if config.Quiet() {
		return
	}
	fmt.Println(Description.Render("  Variable preview"))

	// Show the variable names in a compact grid-like layout.
	// We indent each line and color the names with the secondary color.
	const maxPerLine = 4
	maxShown := 8
	if config.Detailed() {
		maxShown = len(varNames)
	}

	shown := varNames
	truncated := false
	if len(shown) > maxShown {
		shown = shown[:maxShown]
		truncated = true
	}

	for i := 0; i < len(shown); i += maxPerLine {
		end := i + maxPerLine
		if end > len(shown) {
			end = len(shown)
		}

		chunk := shown[i:end]
		styledNames := make([]string, len(chunk))
		for j, name := range chunk {
			styledNames[j] = lipgloss.NewStyle().
				Foreground(ColorSecondary).
				Render(name)
		}

		line := strings.Join(styledNames, lipgloss.NewStyle().
			Foreground(ColorMuted).Render("  "))
		fmt.Printf("    %s\n", line)
	}

	if truncated {
		remaining := len(varNames) - maxShown
		more := lipgloss.NewStyle().
			Foreground(ColorMuted).
			Italic(true).
			Render(fmt.Sprintf("    ... and %d more", remaining))
		fmt.Println(more)
	}
}

// printNoProvidersHelp shows a helpful error message when no provider CLIs are installed.
// It lists all supported providers and how to install their CLI tools.
func printNoProvidersHelp(allProviders []provider.Provider) {
	if config.Quiet() {
		PrintError("No password manager CLI tools found", nil)
		for _, p := range allProviders {
			fmt.Fprintf(os.Stderr, "%s: install the '%s' CLI\n", p.Name(), p.CLICommand())
		}
		return
	}
	fmt.Println()
	PrintBoxError(
		iconPrefix("error")+"No password manager CLI tools found!",
		"",
		"bwenv needs at least one of the following installed:",
	)
	fmt.Println()

	for _, p := range allProviders {
		fmt.Printf("  %s %s\n",
			CrossMark,
			lipgloss.NewStyle().Bold(true).Render(p.Name()),
		)
		fmt.Printf("      CLI command: %s\n",
			lipgloss.NewStyle().Foreground(ColorMuted).Render(p.CLICommand()),
		)
		fmt.Printf("      %s\n\n",
			lipgloss.NewStyle().Foreground(ColorMuted).Italic(true).Render(p.Description()),
		)
	}
}

// printSuccessSummary displays the final success box after .envrc generation.
// Designed to be concise — one box with all info, clear next step.
func printSuccessSummary(p provider.Provider, folder *provider.Folder, itemNames []string, cwd string, varNames []string, rcModified bool, rcFile string, activationMode string) {
	if config.Quiet() {
		if rcModified {
			fmt.Fprintln(os.Stderr, "Activate now: "+shell.SourceCommand(appearance.SafeText(rcFile)))
		}
		fmt.Fprintln(os.Stderr, "Next: bwenv login")
		if activationMode != "shell" {
			printActivationInstructions(activationMode)
		}
		return
	}
	summaryLines := []string{
		iconPrefix("success") + "Setup complete",
		fmt.Sprintf("%s · %s", p.Name(), folder.Name),
	}

	if len(itemNames) > 0 {
		summaryLines = append(summaryLines, fmt.Sprintf("%d selected items · %d variables", len(itemNames), len(varNames)))
	} else {
		summaryLines = append(summaryLines, fmt.Sprintf("Whole folder (including future items) · %d variables", len(varNames)))
	}
	summaryLines = append(summaryLines, "Activation: "+activationMode)
	if config.Detailed() {
		summaryLines = append(summaryLines, "Config: "+ShortenHomePath(cwd)+"/.bwenv.toml")
		if len(itemNames) > 0 {
			summaryLines = append(summaryLines, "Items: "+strings.Join(itemNames, ", "))
		}
	}

	PrintBoxSuccess(summaryLines...)

	fmt.Println()

	if rcModified {
		// Shell RC was modified — user must source it (or restart) to
		// activate the bwenv wrapper and DIRENV_LOG_FORMAT.
		activateCmd := lipgloss.NewStyle().Bold(true).Foreground(ColorPrimary).
			Render(shell.SourceCommand(appearance.SafeText(rcFile)))
		fmt.Fprintf(os.Stderr, "  %s  %s\n",
			lipgloss.NewStyle().Foreground(ColorMuted).Render("Activate now:"),
			activateCmd)

		subHint := lipgloss.NewStyle().Foreground(ColorMuted).Italic(true).
			Render("  Then run 'bwenv login' to load secrets into this shell.")
		fmt.Fprintln(os.Stderr, subHint)

	} else {
		// The session produced during init belongs to this process, not the shell.
		hint := lipgloss.NewStyle().Foreground(ColorMuted).
			Render("Run 'bwenv login' to authenticate and load secrets into this shell.")
		fmt.Fprintf(os.Stderr, "  %s\n", hint)
	}

	if activationMode != "shell" || config.Detailed() {
		printActivationInstructions(activationMode)
	}

	fmt.Println()
}

func printActivationInstructions(mode string) {
	name := shell.CurrentName()
	switch mode {
	case "shell":
		PrintInfo("Recommended for Bash/Zsh/Fish/PowerShell: native hook, no additional CLI required.")
		if name == "powershell" {
			PrintInfo("Manual hook setup: bwenv hook powershell | Out-String | Invoke-Expression")
		} else if name == "fish" {
			PrintInfo("Manual hook setup: bwenv hook fish | source")
		} else {
			PrintInfo("Manual hook setup: eval \"$(bwenv hook " + name + ")\"")
		}
		PrintInfo("After bwenv init, source the displayed shell RC file or open a new terminal, then run 'bwenv login'.")
	case "direnv", "mise":
		PrintInfo("Install " + mode + " and enable its shell hook once in your shell RC file:")
		if name == "fish" {
			command := "direnv hook fish | source"
			if mode == "mise" {
				command = "mise activate fish | source"
			}
			PrintInfo(command)
		} else {
			command := "direnv hook " + name
			if mode == "mise" {
				command = "mise activate " + name
			}
			PrintInfo("eval \"$(" + command + ")\"")
		}
		PrintInfo("Open a new terminal or source your RC file; run 'bwenv login' in the project.")
		if mode == "mise" {
			PrintInfo("Trust the project once: mise trust")
		}
	}
}

func printSetupDetail(message string) {
	if config.Detailed() {
		PrintSuccess(message)
	}
}

func printSetupStep(current, total int, message string) {
	if config.Detailed() {
		PrintStep(current, total, message)
	} else if !config.Quiet() && (current == 2 || current == 3) {
		PrintInfo(message)
	}
}
