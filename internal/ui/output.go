// Package ui — shared output helpers.
// These functions provide styled terminal output used across all commands.
// They wrap Lipgloss styles so the rest of the codebase doesn't need to
// import lipgloss directly for simple status messages.
//
// Every user-facing print function lives here so the styling stays consistent.
// If you need a new kind of output, add it here rather than using fmt.Print
// with inline lipgloss calls scattered across the codebase.
package ui

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/s1ks1/bwenv/v3/internal/appearance"
	"github.com/s1ks1/bwenv/v3/internal/config"
	"github.com/s1ks1/bwenv/v3/internal/output"
	"github.com/s1ks1/bwenv/v3/internal/shell"
)

// Icon uses the configured family, or no decoration in quiet mode.
func Icon(name string) string { return config.Icon(name) }

// iconPrefix avoids an empty icon leaving unwanted spacing.
func iconPrefix(name string) string {
	if icon := Icon(name); icon != "" {
		return icon + " "
	}
	return ""
}

// ── Banner ─────────────────────────────────────────────────────────────────

// PrintBanner displays the application header with version info.
// This is shown at the top of the help output and during init/test flows.
func PrintBanner(version string) {
	if config.Quiet() {
		return
	}
	// Build the banner text with the lock icon and app name.
	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorPrimary).
		Render(iconPrefix("lock") + "bwenv")

	// Strip any existing "v" prefix to avoid "vv2.0.0" when version is already "v2.0.0".
	cleanVersion := strings.TrimPrefix(version, "v")
	ver := lipgloss.NewStyle().
		Foreground(ColorMuted).
		Render("v" + cleanVersion)

	desc := lipgloss.NewStyle().
		Foreground(ColorSecondary).
		Italic(true).
		Render("Sync secrets from your password manager into your shell")

	// Compose the banner content.
	content := fmt.Sprintf("%s %s\n%s", title, ver, desc)
	banner := Banner.Render(content)

	fmt.Println(banner)
}

// ── Single-line status messages ────────────────────────────────────────────

// PrintSuccess prints a success message with a green checkmark prefix.
// Use this for operations that completed without errors.
func PrintSuccess(message string) {
	output.Success(message)
}

// PrintError prints an error message with a red cross prefix and detail line.
// The label provides context about what failed, and err gives the details.
func PrintError(label string, err error) {
	output.Error(label, err)
}

// PrintWarning prints a warning message with an amber indicator prefix.
// Use this for non-fatal issues the user should be aware of.
func PrintWarning(message string) {
	output.Warning(message)
}

// PrintInfo prints an informational message with a blue dot prefix.
// Use this for neutral status updates and hints.
func PrintInfo(message string) {
	output.Info(message)
}

// ── Step progress ──────────────────────────────────────────────────────────

// PrintStep prints a numbered step in a multi-step process.
// Example output: "  [2/6] Authenticating with Bitwarden..."
func PrintStep(step int, total int, message string) {
	num := lipgloss.NewStyle().
		Foreground(ColorPrimary).
		Bold(true).
		Render(fmt.Sprintf("[%d/%d]", step, total))

	fmt.Printf("  %s %s\n", num, message)
}

// ── Key-value and diagnostic lines ─────────────────────────────────────────

// PrintKeyValue prints a label-value pair with aligned formatting.
// The label is rendered in the primary color and padded to a fixed width
// so that multiple key-value lines align nicely.
func PrintKeyValue(label string, value string) {
	if config.Quiet() {
		fmt.Printf("%s: %s\n", label, value)
		return
	}
	styledLabel := lipgloss.NewStyle().
		Foreground(ColorPrimary).
		Bold(true).
		Width(20).
		Render(label)

	fmt.Printf("  %s %s\n", styledLabel, value)
}

// PrintStatusLine prints a single diagnostic status line with a checkmark or cross.
// This is used in the "bwenv test" output for pass/fail checks.
func PrintStatusLine(ok bool, label string, detail string) {
	label, detail = appearance.SafeText(label), appearance.SafeText(detail)
	if config.Quiet() {
		PrintKeyValue(label, detail)
		return
	}
	var mark string
	if ok {
		mark = CheckMark
	} else {
		mark = CrossMark
	}

	line := "  " + strings.TrimSpace(mark+" "+label)
	if detail != "" {
		line += lipgloss.NewStyle().Foreground(ColorMuted).Render("  " + detail)
	}
	fmt.Println(line)
}

// PrintWarningLine prints a diagnostic line with a warning (amber) indicator.
// Used in "bwenv test" when something is not critical but noteworthy.
func PrintWarningLine(label string, detail string) {
	label, detail = appearance.SafeText(label), appearance.SafeText(detail)
	if config.Quiet() {
		PrintKeyValue(label, detail)
		return
	}
	line := "  " + strings.TrimSpace(WarningMark+" "+WarningText.Render(label))
	if detail != "" {
		line += lipgloss.NewStyle().Foreground(ColorMuted).Render("  " + detail)
	}
	fmt.Println(line)
}

// PrintInfoLine prints a diagnostic line with a blue info indicator.
// Used in "bwenv test" for neutral or optional information.
func PrintInfoLine(label string, detail string) {
	label, detail = appearance.SafeText(label), appearance.SafeText(detail)
	if config.Quiet() {
		PrintKeyValue(label, detail)
		return
	}
	line := "  " + strings.TrimSpace(InfoMark+" "+label)
	if detail != "" {
		line += lipgloss.NewStyle().Foreground(ColorMuted).Render("  " + detail)
	}
	fmt.Println(line)
}

// ── Section headers ────────────────────────────────────────────────────────

// PrintSection prints a section header with a bold label and divider.
// Use this to visually separate groups of output lines in diagnostic reports.
func PrintSection(title string) {
	if config.Quiet() {
		return
	}
	fmt.Println()
	styled := lipgloss.NewStyle().
		Bold(true).
		Foreground(ColorPrimary).
		Render(title)
	fmt.Printf("  %s\n", styled)
	fmt.Printf("  %s\n", Divider(40))
}

// ── Boxes ──────────────────────────────────────────────────────────────────

// PrintBoxSuccess prints a success message inside a green bordered box.
// Use this for major milestones like completing the init flow.
func PrintBoxSuccess(lines ...string) {
	for i, line := range lines {
		lines[i] = appearance.SafeText(line)
	}
	if config.Quiet() {
		return
	}
	content := strings.Join(lines, "\n")
	fmt.Println(SuccessBox.Render(content))
}

// PrintBoxError prints an error message inside a red bordered box.
// Use this for critical failures that need user attention.
func PrintBoxError(lines ...string) {
	for i, line := range lines {
		lines[i] = appearance.SafeText(line)
	}
	if config.Quiet() {
		fmt.Fprintln(os.Stderr, strings.Join(lines, "\n"))
		return
	}
	content := strings.Join(lines, "\n")
	fmt.Fprintln(os.Stderr, ErrorBox.Render(content))
}

// PrintBoxWarning prints a warning message inside an amber bordered box.
// Use this for important non-fatal issues.
func PrintBoxWarning(lines ...string) {
	for i, line := range lines {
		lines[i] = appearance.SafeText(line)
	}
	if config.Quiet() {
		fmt.Println(strings.Join(lines, "\n"))
		return
	}
	content := strings.Join(lines, "\n")
	fmt.Println(WarningBox.Render(content))
}

// ── Formatting helpers ─────────────────────────────────────────────────────

// FormatSecretHidden returns a placeholder string for a hidden secret value.
// Used when displaying secrets in non-debug mode.
func FormatSecretHidden() string {
	return lipgloss.NewStyle().
		Foreground(ColorMuted).
		Italic(true).
		Render("••••••••")
}

// FormatProviderTag returns a styled tag for a provider name (e.g. "[bitwarden]").
// This is used in .envrc headers and status messages.
func FormatProviderTag(slug string) string {
	return lipgloss.NewStyle().
		Foreground(ColorSecondary).
		Bold(true).
		Render("[" + slug + "]")
}

// ShortenHomePath replaces the user's home directory prefix with "~"
// for more compact and readable display in status messages.
func ShortenHomePath(path string) string {
	return shell.ShortenHomePath(path)
}

// OnOff returns a styled "ON" or "OFF" string for boolean config values.
func OnOff(val bool) string {
	if val {
		return lipgloss.NewStyle().Foreground(ColorSuccess).Bold(true).Render("ON")
	}
	return lipgloss.NewStyle().Foreground(ColorError).Bold(true).Render("OFF")
}
