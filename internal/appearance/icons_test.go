package appearance

import (
	"testing"
	"unicode/utf8"

	"github.com/charmbracelet/lipgloss"
)

func TestIconFamiliesHaveConsistentTerminalWidths(t *testing.T) {
	for name := range icons {
		for _, style := range IconStyles {
			got := Icon(style, name)
			width := 1
			if style == "emoji" {
				width = 2
			} else if style == "none" {
				width = 0
			}
			if lipgloss.Width(got) != width {
				t.Errorf("%s/%s: width %d, want %d", style, name, lipgloss.Width(got), width)
			}
			if style == "nerd" {
				r, _ := utf8.DecodeRuneInString(got)
				if r < 0xea60 || r > 0xecff || utf8.RuneCountInString(got) != 1 {
					t.Errorf("%s: expected a Codicon, got %q", name, got)
				}
			}
		}
	}
	for _, style := range IconStyles {
		if Icon(style, "unknown") != Icon(style, "terminal") {
			t.Errorf("fallback escaped %s family", style)
		}
	}
}
