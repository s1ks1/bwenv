package appearance

import (
	"strings"
	"unicode"

	"github.com/charmbracelet/x/ansi"
)

// SafeText renders an untrusted name, path or diagnostic as one terminal line.
// Strip terminal commands before adding our own styles. Preserve ordinary Unicode
// (including emoji joiners) but remove controls and bidirectional overrides.
// This is display-only: never use it to transform secret values or provider IDs.
func SafeText(text string) string {
	text = ansi.Strip(text)
	text = strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return ' '
		}
		if unicode.IsControl(r) || r == '\u061c' || r == '\u200e' || r == '\u200f' ||
			(r >= '\u202a' && r <= '\u202e') || (r >= '\u2066' && r <= '\u2069') {
			return -1
		}
		return r
	}, text)
	return strings.Join(strings.Fields(text), " ")
}
