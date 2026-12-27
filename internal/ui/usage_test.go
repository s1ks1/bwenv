package ui

import (
	"io"
	"os"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"github.com/s1ks1/bwenv/v3/internal/appearance"
	"github.com/s1ks1/bwenv/v3/internal/config"
)

func captureHelp(t *testing.T, command string, all bool) string {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "help")
	if err != nil {
		t.Fatal(err)
	}
	previous := os.Stdout
	os.Stdout = f
	defer func() { os.Stdout = previous; f.Close() }()
	PrintHelp("v3.0.0-test", command, all)
	if _, err := f.Seek(0, 0); err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(f)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestHelpPresentationModes(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	config.Invalidate()
	t.Cleanup(func() { config.Invalidate(); ApplyTheme("nordic") })
	profile := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(profile) })
	for _, detail := range appearance.Details {
		for _, icons := range appearance.IconStyles {
			t.Run(detail+"/"+icons, func(t *testing.T) {
				cfg := config.DefaultConfig()
				cfg.OutputDetail, cfg.IconStyle = detail, icons
				if err := config.Save(cfg); err != nil {
					t.Fatal(err)
				}
				ApplyTheme(cfg.Theme)
				got := captureHelp(t, "", false)
				for _, command := range []string{"init", "login", "list", "refresh", "status", "lock", "doctor"} {
					if !strings.Contains(got, command) {
						t.Fatalf("missing %s: %s", command, got)
					}
				}
				if strings.Contains(got, "Daily workflow") != (detail == "detailed") {
					t.Fatalf("unexpected workflow: %s", got)
				}
				if strings.Contains(got, "\x1b[") != (detail != "quiet") {
					t.Fatalf("unexpected color: %q", got)
				}
				if strings.Contains(got, appearance.Icon(icons, "init")) && icons != "none" && detail == "quiet" {
					t.Fatalf("quiet help contains icons: %s", got)
				}
				if detail != "quiet" && icons != "none" {
					for _, command := range []string{"init", "login", "list", "refresh", "status", "lock", "doctor"} {
						icon := appearance.Icon(icons, command)
						if !strings.Contains(got, icon) {
							t.Fatalf("missing icon %s", command)
						}
						width := 1
						if icons == "emoji" {
							width = 2
						}
						if lipgloss.Width(icon) != width {
							t.Fatalf("%s icon has width %d", command, lipgloss.Width(icon))
						}
					}
				}
				context := captureHelp(t, "lock", false)
				if !strings.Contains(context, "Usage: bwenv lock [--shell bash|zsh|fish|powershell]") {
					t.Fatalf("lost contextual usage: %s", context)
				}
				all := captureHelp(t, "", true)
				for _, command := range []string{"disallow", "export", "deactivate", "logout", "help"} {
					if !strings.Contains(all, command) {
						t.Fatalf("missing extended command: %s", command)
					}
				}
			})
		}
	}
}
