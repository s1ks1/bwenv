package appearance

// IconStyles select one family throughout the interface. Nerd uses Codicons exclusively.
var IconStyles = []string{"unicode", "emoji", "nerd", "none"}

type iconSet struct {
	unicode, nerd, emoji string
}

// Codepoints follow the official Nerd Fonts Codicons mapping:
// https://raw.githubusercontent.com/ryanoasis/nerd-fonts/master/css/nerd-fonts-generated.css
var icons = map[string]iconSet{
	"success":   {"✓", "\ueab2", "✅"},
	"error":     {"×", "\uea76", "❌"},
	"warning":   {"△", "\uea6c", "⚠️"},
	"info":      {"·", "\uea74", "ℹ️"},
	"arrow":     {"›", "\ueab6", "➡️"},
	"init":      {"◇", "\uea83", "📦"},
	"login":     {"↗", "\ueb11", "🔑"},
	"list":      {"≡", "\ueb17", "📋"},
	"refresh":   {"↻", "\uea77", "🔄"},
	"status":    {"◉", "\ueacd", "📊"},
	"lock":      {"▪", "\uea75", "🔒"},
	"unlock":    {"▫", "\ueb74", "🔓"},
	"doctor":    {"⊕", "\ueb6d", "🩺"},
	"allow":     {"✓", "\ueab2", "✅"},
	"disallow":  {"⊘", "\ueabd", "🚫"},
	"remove":    {"×", "\uea81", "🗑️"},
	"config":    {"⊙", "\ueb51", "⚙️"},
	"terminal":  {"›", "\uea85", "💻"},
	"help":      {"?", "\ueaa4", "❓"},
	"search":    {"⌕", "\uea6d", "🔍"},
	"checked":   {"☑", "\ueab2", "✅"},
	"unchecked": {"☐", "\ueabc", "⬜"},
}

func Icon(style, name string) string {
	if style == "none" {
		return ""
	}
	pair, ok := icons[name]
	if !ok {
		pair = icons["terminal"]
	}
	if style == "nerd" {
		return pair.nerd
	}
	if style == "emoji" {
		return pair.emoji
	}
	return pair.unicode
}
