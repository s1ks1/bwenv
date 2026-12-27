package ui

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/s1ks1/bwenv/v3/internal/appearance"
	"github.com/s1ks1/bwenv/v3/internal/config"
)

func TestConfigFocusDoesNotShiftSettings(t *testing.T) {
	for _, detail := range []string{"quiet", "normal", "detailed"} {
		for _, icons := range appearance.IconStyles {
			t.Run(detail+"/"+icons, func(t *testing.T) {
				cfg := config.DefaultConfig()
				cfg.OutputDetail, cfg.IconStyle, cfg.ShowEmoji = detail, icons, icons != "none"
				m := NewConfigFlow(cfg)
				for cursor := range m.options {
					m.cursor = cursor
					rows := 0
					for _, line := range strings.Split(ansi.Strip(m.View()), "\n") {
						if !strings.HasPrefix(strings.TrimSpace(line), "[") {
							continue
						}
						if !strings.HasPrefix(line, "  [") {
							t.Fatalf("setting moved horizontally at cursor %d: %q", cursor, line)
						}
						if rows == cursor {
							focus := cfg.Icon("arrow")
							if focus == "" {
								focus = "(current)"
							}
							if !strings.HasSuffix(line, "  "+focus) {
								t.Fatalf("focus must follow the selected setting: %q", line)
							}
						}
						rows++
					}
					if rows != len(m.options) {
						t.Fatalf("rendered %d settings; want %d", rows, len(m.options))
					}
				}
			})
		}
	}
}

func TestQuietSettingsDisableAppearanceWithoutLosingChoices(t *testing.T) {
	defer ApplyTheme("nordic")
	for _, theme := range appearance.Names {
		for _, icons := range appearance.IconStyles {
			for _, startQuiet := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%s/startQuiet=%t", theme, icons, startQuiet), func(t *testing.T) {
					cfg := config.DefaultConfig()
					cfg.Theme, cfg.IconStyle, cfg.ShowEmoji = theme, icons, icons != "none"
					if startQuiet {
						cfg.OutputDetail = "quiet"
					}
					m := NewConfigFlow(cfg)
					if !startQuiet {
						m.cursor = 4
						updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
						m = updated.(ConfigFlowModel)
					}
					quiet := m.ToConfig()
					for _, cursor := range []int{1, 3} {
						m.cursor = cursor
						for _, press := range []tea.KeyMsg{{Type: tea.KeyEnter}, {Type: tea.KeySpace}} {
							updated, cmd := m.Update(press)
							m = updated.(ConfigFlowModel)
							if m.ToConfig() != quiet || cmd != nil {
								t.Fatal("inactive option changed settings or exited the editor")
							}
						}
						view := strings.Join(strings.Fields(ansi.Strip(m.View())), " ")
						for _, label := range []string{"Icon style (inactive in quiet)", "Theme (inactive in quiet)", "Your choice is kept", "select normal or detailed"} {
							if !strings.Contains(view, label) {
								t.Fatalf("missing %q in quiet settings: %s", label, view)
							}
						}
						if strings.Contains(view, "toggle") || strings.Contains(view, "3 variables loaded") {
							t.Fatal("inactive option offers a toggle or decorative preview")
						}
					}
					m.cursor = 4
					for _, detail := range []string{"normal", "detailed"} {
						updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
						m = updated.(ConfigFlowModel)
						got := m.ToConfig()
						if got.OutputDetail != detail || got.Theme != theme || got.Icons() != icons {
							t.Fatalf("appearance choices were not restored: %+v", got)
						}
						if strings.Contains(m.View(), "inactive in quiet") || !strings.Contains(m.View(), "3 variables loaded") {
							t.Fatal("appearance settings or preview remain inactive outside quiet")
						}
					}
					for _, cursor := range []int{1, 3} {
						m.cursor = cursor
						before := m.ToConfig()
						updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
						m = updated.(ConfigFlowModel)
						if m.ToConfig() == before {
							t.Fatal("appearance choice cannot be changed after leaving quiet")
						}
					}
				})
			}
		}
	}
}

func TestQuietSettingsSaveAndReloadPreservesAppearance(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	config.Invalidate()
	t.Cleanup(config.Invalidate)
	cfg := config.DefaultConfig()
	cfg.Theme, cfg.IconStyle = "dracula", "emoji"
	m := NewConfigFlow(cfg)
	m.cursor = 4
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(ConfigFlowModel)
	if err := config.Save(m.ToConfig()); err != nil {
		t.Fatal(err)
	}
	config.Invalidate()
	saved, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if saved.OutputDetail != "quiet" || saved.Theme != cfg.Theme || saved.IconStyle != cfg.IconStyle || saved.ShowEmoji != cfg.ShowEmoji {
		t.Fatalf("quiet save lost appearance preferences: %+v", saved)
	}
	m = NewConfigFlow(saved)
	m.cursor = 4
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(ConfigFlowModel)
	if got := m.ToConfig(); got.OutputDetail != "normal" || got.Theme != cfg.Theme || got.IconStyle != cfg.IconStyle {
		t.Fatalf("reopened settings lost appearance preferences: %+v", got)
	}
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if !updated.(ConfigFlowModel).Cancelled() {
		t.Fatal("cancel shortcut did not exit")
	}
	if got, _ := config.Load(); got != saved {
		t.Fatal("cancel changed saved settings")
	}
}

func TestConfigCyclesActivationWithoutChangingOtherPreferences(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.ShowEmoji = false
	m := NewConfigFlow(cfg)
	for _, want := range []string{"direnv", "mise", "shell"} {
		updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		m = updated.(ConfigFlowModel)
		got := m.ToConfig()
		if got.ActivationMode != want || got.ShowEmoji != cfg.ShowEmoji || got.ShowExportSummary != cfg.ShowExportSummary {
			t.Fatalf("config = %+v; expected hook %s and preserved preferences", got, want)
		}
	}
}

func TestConfigPresentationChoicesPreserveIndependentPreferences(t *testing.T) {
	defer ApplyTheme("nordic")
	cfg := config.DefaultConfig()
	cfg.ShowExportSummary = false // Existing hidden preference must survive saves.
	m := NewConfigFlow(cfg)
	m.cursor = 3
	for _, want := range append(append([]string{}, appearance.Names[1:]...), appearance.Names[0]) {
		updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		m = updated.(ConfigFlowModel)
		got := m.ToConfig()
		if got.Theme != want || got.OutputDetail != cfg.OutputDetail || got.ShowExportSummary {
			t.Fatalf("theme changed independent preferences: %+v", got)
		}
		if m.View() == "" {
			t.Fatal("empty preview")
		}
	}
	m.cursor = 4
	for _, want := range []string{"quiet", "normal", "detailed"} {
		updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		m = updated.(ConfigFlowModel)
		if got := m.ToConfig(); got.OutputDetail != want || got.Theme != cfg.Theme || got.ShowExportSummary {
			t.Fatalf("detail changed independent preferences: %+v", got)
		}
	}
	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("S")})
	if !updated.(ConfigFlowModel).Saved() || cmd == nil {
		t.Fatal("displayed Save shortcut does not work")
	}
}

func TestIconChoicePreviewUsesUnsavedPreferences(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	config.Invalidate()
	t.Cleanup(config.Invalidate)
	cfg := config.DefaultConfig()
	if err := config.Save(cfg); err != nil {
		t.Fatal(err)
	}
	m := NewConfigFlow(cfg)
	m.cursor = 1
	for _, want := range []string{"emoji", "nerd", "none", "unicode"} {
		updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		m = updated.(ConfigFlowModel)
		got := m.ToConfig()
		if got.IconStyle != want || got.ShowEmoji != (want != "none") {
			t.Fatalf("icons: %+v", got)
		}
		view := m.View()
		if want != "none" && !strings.Contains(view, appearance.Icon(want, "success")) {
			t.Fatalf("preview did not use unsaved %s icon: %s", want, view)
		}
		if want != "none" && !strings.Contains(view, appearance.Icon(want, "arrow")) {
			t.Fatalf("settings cursor did not use unsaved %s style", want)
		}
		if want == "none" && !strings.Contains(view, "(current)") {
			t.Fatal("settings focus invisible without icons")
		}
		saved, _ := config.Load()
		if saved != cfg {
			t.Fatalf("preview changed persisted preferences: %+v", saved)
		}
	}
	m.cursor = 4
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(ConfigFlowModel)
	if got := m.ToConfig(); got.OutputDetail != "quiet" || got.IconStyle != "unicode" {
		t.Fatalf("quiet lost icon preference: %+v", got)
	}
	if strings.Contains(m.View(), "3 variables loaded") {
		t.Fatal("quiet preview includes routine confirmation")
	}
}
