// Package output renders concise terminal messages shared by commands and hooks.
// Messages go to stderr; stdout remains safe for shell evaluation.
package output

import (
	"errors"
	"fmt"
	"os"

	"github.com/charmbracelet/lipgloss"
	"github.com/s1ks1/bwenv/v3/internal/appearance"
	"github.com/s1ks1/bwenv/v3/internal/config"
	"github.com/s1ks1/bwenv/v3/internal/provider"
)

func Success(message string) {
	if config.Quiet() {
		return
	}
	print("success", message)
}
func Warning(message string) { print("warning", message) }
func Info(message string)    { print("info", message) }
func Error(label string, err error) {
	message := label
	if err != nil {
		detail := err.Error()
		switch {
		case errors.Is(err, provider.ErrProviderTimeout):
			detail = "Provider timed out · try again"
		case errors.Is(err, provider.ErrSessionExpired), errors.Is(err, provider.ErrNotAuthenticated):
			detail = "Session locked or expired · run bwenv login"
		case errors.Is(err, provider.ErrProviderUnavailable):
			detail = "Provider unavailable · check the CLI and run bwenv login"
		case errors.Is(err, provider.ErrMalformedProviderResponse):
			detail = "Provider returned an invalid response"
		}
		message += ": " + detail
	}
	print("error", message)
}

func print(kind, message string) {
	// Keep subprocess errors and user-provided names on one readable line.
	message = appearance.SafeText(message)
	cfg, _ := config.Load()
	if cfg.OutputDetail == "quiet" {
		fmt.Fprintln(os.Stderr, "bwenv: "+message)
		return
	}
	p := appearance.Theme(cfg.Theme)
	c := p.Muted
	switch kind {
	case "success":
		c = p.Success
	case "warning":
		c = p.Warning
	case "error":
		c = p.Error
	}
	style := lipgloss.NewStyle().Foreground(c)
	prefix := ""
	if icon := cfg.Icon(kind); icon != "" {
		prefix = style.Render(icon) + " "
	}
	fmt.Fprintf(os.Stderr, "  %s%s\n", prefix, style.Render("bwenv · "+message))
}

// Detail displays optional context only when requested.
func Detail(message string) {
	if config.Detailed() {
		Info(message)
	}
}
