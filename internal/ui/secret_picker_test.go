package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/s1ks1/bwenv/v3/internal/provider"
)

func TestPickerRequiresExplicitScope(t *testing.T) {
	m := NewSecretPicker([]provider.SecretItem{{ID: "1", Name: "API"}, {ID: "2", Name: "Database"}}, "Provider", "Folder")
	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(SecretPickerModel)
	if cmd != nil || m.validation == "" || m.WholeFolder() {
		t.Fatal("empty selection should stay in picker")
	}
	m.searchInput.SetValue("API")
	m.applyFilter()
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a")})
	m = updated.(SecretPickerModel)
	if got := m.Selected(); len(got) != 1 || got[0].ID != "1" || m.WholeFolder() {
		t.Fatalf("visible selection = %v", got)
	}
	m.searchInput.SetValue("Database")
	m.applyFilter()
	updated, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(SecretPickerModel)
	if cmd == nil || m.selectedCount() != 1 {
		t.Fatal("selection outside filter was lost")
	}
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("A")})
	m = updated.(SecretPickerModel)
	if !m.WholeFolder() {
		t.Fatal("explicit whole-folder scope not enabled")
	}
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeySpace})
	m = updated.(SecretPickerModel)
	if m.WholeFolder() || len(m.Selected()) != 2 {
		t.Fatal("individual toggle should return to explicit IDs")
	}
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = updated.(SecretPickerModel)
	if !m.Cancelled() || m.WholeFolder() || len(m.Selected()) != 0 {
		t.Fatal("cancel retained a usable selection")
	}
}

func TestPickerSearchEnterDoesNotSubmit(t *testing.T) {
	m := NewSecretPicker([]provider.SecretItem{{ID: "1", Name: "API"}}, "Provider", "Folder")
	m.selected["1"] = true
	m.searching = true
	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(SecretPickerModel)
	if cmd != nil || m.searching {
		t.Fatal("search Enter must finish search before confirming scope")
	}
}
