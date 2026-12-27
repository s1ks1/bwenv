package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/s1ks1/bwenv/v3/internal/appearance"
	"github.com/s1ks1/bwenv/v3/internal/config"
	"github.com/s1ks1/bwenv/v3/internal/provider"
)

type displayProvider struct {
	provider.Provider
	name string
}

func (p displayProvider) Name() string        { return p.name }
func (p displayProvider) Description() string { return "Example provider" }
func (p displayProvider) CLICommand() string  { return "example" }
func (p displayProvider) IsAvailable() bool   { return true }

func TestPickersRespectIconStyleAndAlignRows(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	config.Invalidate()
	t.Cleanup(func() { config.Invalidate(); ApplyTheme("nordic") })
	for _, detail := range appearance.Details {
		for _, style := range appearance.IconStyles {
			t.Run(detail+"/"+style, func(t *testing.T) {
				cfg := config.DefaultConfig()
				cfg.OutputDetail, cfg.IconStyle = detail, style
				if err := config.Save(cfg); err != nil {
					t.Fatal(err)
				}
				ApplyTheme(cfg.Theme)
				folders := NewFolderPicker([]provider.Folder{{Name: "Alpha"}, {Name: "Bravo"}}, "Example")
				items := NewSecretPicker([]provider.SecretItem{{ID: "1", Name: "Alpha"}, {ID: "2", Name: "Bravo"}}, "Example", "Folder")
				items.selected["1"] = true
				providers := NewProviderPicker([]provider.Provider{displayProvider{name: "Alpha"}, displayProvider{name: "Bravo"}})
				for _, view := range []string{folders.View(), items.View(), providers.View()} {
					view = ansi.Strip(view)
					columns := map[string]int{}
					for _, line := range strings.Split(view, "\n") {
						for _, name := range []string{"Alpha", "Bravo"} {
							if index := strings.Index(line, name); index >= 0 {
								columns[name] = lipgloss.Width(line[:index])
							}
						}
					}
					if len(columns) != 2 || columns["Alpha"] != columns["Bravo"] {
						t.Fatalf("misaligned rows: %v\n%s", columns, view)
					}
					marker := cfg.Icon("arrow")
					if marker == "" {
						marker = "current:"
					}
					if !strings.Contains(view, marker) {
						t.Fatalf("keyboard focus invisible: %s", view)
					}
					for _, other := range []string{"unicode", "emoji", "nerd"} {
						if cfg.Icon("arrow") != appearance.Icon(other, "arrow") && strings.Contains(view, appearance.Icon(other, "arrow")) {
							t.Fatalf("unexpected %s cursor: %s", other, view)
						}
					}
				}
				for _, checked := range []bool{false, true} {
					name, text := "unchecked", "off"
					if checked {
						name, text = "checked", "on "
					}
					want := cfg.Icon(name)
					if want == "" {
						want = text
					}
					if selectionLabel(checked) != want || !strings.Contains(items.View(), want) {
						t.Fatalf("incorrect %s selection indicator", name)
					}
				}
				folders.searching, items.searching = true, true
				prompt := cfg.Icon("search")
				if prompt == "" {
					prompt = "Search:"
				}
				for _, view := range []string{folders.View(), items.View()} {
					if !strings.Contains(view, prompt) {
						t.Fatalf("incorrect search prompt: %s", view)
					}
					if cfg.Icon("search") != "🔍" && strings.Contains(view, "🔍") {
						t.Fatalf("emoji search leaked into %s/%s", detail, style)
					}
				}
			})
		}
	}
}

func TestPickerDisplayRejectsTerminalCommandsWithoutChangingSelection(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	config.Invalidate()
	t.Cleanup(config.Invalidate)
	raw := "Production\x1b]52;c;cHJpdmF0ZQ==\a\nVault\u202e"
	folders := NewFolderPicker([]provider.Folder{{ID: "vault-id", Name: raw}}, raw)
	items := NewSecretPicker([]provider.SecretItem{{ID: "item-id", Name: raw}}, raw, raw)
	items.selected["item-id"] = true
	for _, view := range []string{folders.View(), items.View()} {
		if strings.ContainsAny(view, "\a\u202e") || strings.Contains(view, "]52;") || strings.Contains(view, "cHJpdmF0ZQ==") {
			t.Fatalf("terminal command reached the screen: %q", view)
		}
		if !strings.Contains(ansi.Strip(view), "Production Vault") {
			t.Fatalf("name disappeared: %q", view)
		}
	}
	selected := items.Selected()
	if len(selected) != 1 || selected[0].ID != "item-id" || selected[0].Name != raw || folders.allFolders[0].Name != raw {
		t.Fatal("display sanitization changed the provider selection")
	}
}
