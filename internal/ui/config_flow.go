// Package ui — config flow for interactive settings management.
// This file implements the "bwenv config" command which lets users
// choose an activation hook, theme, output detail and display preferences.
package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/s1ks1/bwenv/v3/internal/appearance"
	"github.com/s1ks1/bwenv/v3/internal/config"
)

// configOption represents a boolean or choice setting in the config TUI.
type configOption struct {
	key         string // Internal key for identification.
	label       string // Display label shown to the user.
	description string // Help text explaining what this setting does.
	value       string
	enabled     bool // Current value of the setting.
}

// ConfigFlowModel is the Bubble Tea model for the interactive config editor.
// Enter or Space cycles the selected setting and updates its preview.
type ConfigFlowModel struct {
	original  config.Config
	options   []configOption
	cursor    int
	saved     bool
	cancelled bool
	width     int
}

// NewConfigFlow creates a new config flow model, pre-populated with the
// current settings loaded from disk (or defaults if no config exists).
func NewConfigFlow(cfg config.Config) ConfigFlowModel {
	options := []configOption{
		{key: "activation_mode", label: "Default Activation Hook", value: cfg.ActivationMode,
			description: "shell: native, no extra tools (experimental). direnv/mise: require their CLI and shell hook. Applies to new projects; --activation overrides it."},
		{
			key:         "icon_style",
			label:       "Icon style",
			description: "unicode: text symbols. emoji: colorful pictograms. nerd: Codicons (requires a Nerd Font). none: no icons. Quiet output always hides decorations.",
			value:       cfg.Icons(),
		},
		{
			key:         "show_direnv_output",
			label:       "Show Direnv Output",
			description: "Show direnv loading/unloading messages (hidden by default for cleaner output)",
			enabled:     cfg.ShowDirenvOutput,
		},
		{key: "theme", label: "Theme", value: cfg.Theme, description: "Choose a palette. The preview updates immediately; Escape cancels changes."},
		{key: "output_detail", label: "Output detail", value: cfg.OutputDetail, description: "quiet: essential plain text; pauses theme and icons. normal: short results. detailed (default): extra context. Interactive choices stay visible in every mode."},
	}

	return ConfigFlowModel{
		original: cfg,
		options:  options,
		cursor:   0,
		width:    60,
	}
}

// Init is the Bubble Tea initialization function. No initial command is needed.
func (m ConfigFlowModel) Init() tea.Cmd {
	return nil
}

func (m ConfigFlowModel) optionInactive(opt configOption) bool {
	return (opt.key == "theme" || opt.key == "icon_style") && m.ToConfig().OutputDetail == "quiet"
}

// Update handles keyboard input for the config flow.
func (m ConfigFlowModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width

	case tea.KeyMsg:
		switch {
		// Navigate up.
		case key.Matches(msg, key.NewBinding(key.WithKeys("up", "k"))):
			if m.cursor > 0 {
				m.cursor--
			} else {
				m.cursor = len(m.options) - 1
			}

		// Navigate down.
		case key.Matches(msg, key.NewBinding(key.WithKeys("down", "j"))):
			if m.cursor < len(m.options)-1 {
				m.cursor++
			} else {
				m.cursor = 0
			}

		// Toggle the current option.
		case key.Matches(msg, key.NewBinding(key.WithKeys("enter", " "))):
			if m.cursor >= 0 && m.cursor < len(m.options) && !m.optionInactive(m.options[m.cursor]) {
				if m.options[m.cursor].key == "activation_mode" {
					switch m.options[m.cursor].value {
					case "shell":
						m.options[m.cursor].value = "direnv"
					case "direnv":
						m.options[m.cursor].value = "mise"
					default:
						m.options[m.cursor].value = "shell"
					}
				} else if m.options[m.cursor].key == "theme" || m.options[m.cursor].key == "output_detail" || m.options[m.cursor].key == "icon_style" {
					choices := appearance.Names
					if m.options[m.cursor].key == "output_detail" {
						choices = appearance.Details
					}
					if m.options[m.cursor].key == "icon_style" {
						choices = appearance.IconStyles
					}
					for i, value := range choices {
						if value == m.options[m.cursor].value {
							m.options[m.cursor].value = choices[(i+1)%len(choices)]
							break
						}
					}
					ApplyTheme(m.ToConfig().Theme)
				} else {
					m.options[m.cursor].enabled = !m.options[m.cursor].enabled
				}
			}

		// Save and exit.
		case key.Matches(msg, key.NewBinding(key.WithKeys("s", "S", "ctrl+s"))):
			m.saved = true
			return m, tea.Quit

		// Cancel and exit without saving.
		case key.Matches(msg, key.NewBinding(key.WithKeys("esc", "q", "ctrl+c"))):
			m.cancelled = true
			return m, tea.Quit
		}
	}

	return m, nil
}

// View renders the config editor UI.
func (m ConfigFlowModel) View() string {
	var b strings.Builder
	cfg := m.ToConfig()

	// Title.
	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorPrimary).
		Render("bwenv Settings")

	b.WriteString(title)
	b.WriteString("\n")

	subtitle := lipgloss.NewStyle().
		Foreground(ColorMuted).
		Italic(true).
		Render("  Enter/Space changes active options; S saves")

	b.WriteString(subtitle)
	b.WriteString("\n\n")

	// Render each option.
	for i, opt := range m.options {
		isSelected := i == m.cursor
		inactive := m.optionInactive(opt)
		if inactive {
			opt.label += " (inactive in quiet)"
			opt.description = "Inactive while Output detail is quiet. Your choice is kept; select normal or detailed to use it again."
		}

		// Toggle indicator.
		var toggle string
		if inactive {
			toggle = Description.Render("[" + opt.value + "]")
		} else if opt.value != "" {
			toggle = lipgloss.NewStyle().Foreground(ColorPrimary).Bold(true).Render("[" + opt.value + "]")
		} else if opt.enabled {
			toggle = lipgloss.NewStyle().
				Foreground(ColorSuccess).
				Bold(true).
				Render("[ON] ")
		} else {
			toggle = lipgloss.NewStyle().
				Foreground(ColorError).
				Bold(true).
				Render("[OFF]")
		}

		if isSelected {
			// Keep focus after the label so icon changes cannot shift settings.
			name := lipgloss.NewStyle().
				Bold(true).
				Foreground(ColorPrimary).
				Render(opt.label)
			if inactive {
				name = Description.Render(opt.label)
			}

			focus := cfg.Icon("arrow")
			if focus == "" {
				focus = "(current)"
			}
			b.WriteString(fmt.Sprintf("  %s  %s  %s\n", toggle, name, Prompt.Render(focus)))

			// Show description for the selected item.
			desc := lipgloss.NewStyle().
				Foreground(ColorMuted).
				Italic(true).
				Width(max(20, min(m.width-8, 70))).
				PaddingLeft(2).
				Render(opt.description)
			b.WriteString(fmt.Sprintf("      %s\n", desc))
		} else {
			// Non-selected option — dimmer styling.
			name := lipgloss.NewStyle().
				Foreground(lipgloss.AdaptiveColor{Light: "#374151", Dark: "#D1D5DB"}).
				Render(opt.label)
			if inactive {
				name = Description.Render(opt.label)
			}

			b.WriteString(fmt.Sprintf("  %s  %s\n", toggle, name))
		}

		// Spacing between items.
		if i < len(m.options)-1 {
			b.WriteString("\n")
		}
	}

	// Preview uses the unsaved preferences, without changing persistent config.
	marker := cfg.Icon("success")
	if marker != "" {
		marker += " "
	}
	preview := "Preview\nOnly errors and next steps; no color, icons or routine confirmations"
	if cfg.OutputDetail != "quiet" {
		preview = Subtitle.Render("Preview") + "\n" + SuccessText.Render(marker+"3 variables loaded")
		if cfg.OutputDetail == "detailed" {
			preview += "\n" + Description.Render("Bitwarden / Example · API_KEY, DB_URL, PORT")
		}
		preview = StatusBox.Render(preview)
	}
	b.WriteString("\n" + preview + "\n\n")
	if m.cursor >= 0 && m.cursor < len(m.options) && m.optionInactive(m.options[m.cursor]) {
		b.WriteString(helpBar("up/down", "navigate", "s", "save", "esc", "cancel"))
	} else {
		b.WriteString(helpBar("up/down", "navigate", "enter", "toggle", "s", "save", "esc", "cancel"))
	}

	return b.String()
}

// Saved returns true if the user chose to save settings.
func (m ConfigFlowModel) Saved() bool {
	return m.saved
}

// Cancelled returns true if the user cancelled without saving.
func (m ConfigFlowModel) Cancelled() bool {
	return m.cancelled
}

// ToConfig converts the current option states back into a Config struct.
func (m ConfigFlowModel) ToConfig() config.Config {
	cfg := m.original
	for _, opt := range m.options {
		switch opt.key {
		case "activation_mode":
			cfg.ActivationMode = opt.value
		case "icon_style":
			cfg.IconStyle = opt.value
			cfg.ShowEmoji = opt.value != "none"
		case "show_direnv_output":
			cfg.ShowDirenvOutput = opt.enabled
		case "theme":
			cfg.Theme = opt.value
		case "output_detail":
			cfg.OutputDetail = opt.value
		}
	}
	return cfg
}

// RunConfigFlow executes the interactive config editor and saves the result.
// This is the main entry point for the "bwenv config" command.
func RunConfigFlow(version string) error {
	PrintBanner(version)

	// Load current config (or defaults).
	cfg, err := config.Load()
	if err != nil {
		PrintWarning(fmt.Sprintf("Could not load config: %v (using defaults)", err))
		cfg = config.DefaultConfig()
	}

	ApplyTheme(cfg.Theme)
	defer func() { current, _ := config.Load(); ApplyTheme(current.Theme) }()

	// Show config file location.
	if path, pathErr := config.ConfigPath(); pathErr == nil && config.Detailed() {
		PrintInfo(fmt.Sprintf("Config file: %s", path))
	}
	fmt.Println()

	// Launch the interactive TUI.
	model := NewConfigFlow(cfg)
	program := tea.NewProgram(model)

	finalModel, err := program.Run()
	if err != nil {
		return fmt.Errorf("config editor failed: %w", err)
	}

	result := finalModel.(ConfigFlowModel)

	if result.Cancelled() {
		fmt.Println()
		PrintWarning("Cancelled — no changes saved")
		return nil
	}

	if result.Saved() {
		newCfg := result.ToConfig()
		if err := config.Save(newCfg); err != nil {
			return fmt.Errorf("failed to save config: %w", err)
		}

		fmt.Println()
		PrintSuccess("Settings saved")
		fmt.Println()

		// Show a summary of what was set.
		if config.Detailed() {
			printConfigSummary(newCfg)
		}

		return nil
	}

	// If neither saved nor cancelled (shouldn't happen), treat as cancel.
	fmt.Println()
	PrintWarning("No changes saved")
	return nil
}

// printConfigSummary displays the current configuration values in a compact format.
func printConfigSummary(cfg config.Config) {
	PrintKeyValue("Default Hook", cfg.ActivationMode+" (new projects)")

	PrintKeyValue("Icon style", cfg.Icons())
	PrintKeyValue("Direnv Output", OnOff(cfg.ShowDirenvOutput))
	PrintKeyValue("Theme", cfg.Theme)
	PrintKeyValue("Output detail", cfg.OutputDetail)
	fmt.Println()

	hint := lipgloss.NewStyle().
		Foreground(ColorMuted).
		Italic(true).
		Render("  Settings take effect on next bwenv invocation.")
	fmt.Println(hint)
	fmt.Println()
}
