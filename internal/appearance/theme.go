// Package appearance defines terminal palettes independently of output detail.
package appearance

import "github.com/charmbracelet/lipgloss"

var Names = []string{"nordic", "hacker", "bauhaus", "simple", "swiss", "dracula"}
var Details = []string{"quiet", "normal", "detailed"}

type Palette struct {
	Primary, Secondary, Success, Warning, Error, Muted, Subtle lipgloss.AdaptiveColor
	Border                                                     lipgloss.Border
}

func color(light, dark string) lipgloss.AdaptiveColor {
	return lipgloss.AdaptiveColor{Light: light, Dark: dark}
}

func Theme(name string) Palette {
	p := Palette{color("#356072", "#88C0D0"), color("#6A5678", "#B48EAD"), color("#477344", "#A3BE8C"), color("#906200", "#EBCB8B"), color("#B23B49", "#BF616A"), color("#596575", "#A5AFBF"), color("#A5AFBF", "#4C566A"), lipgloss.RoundedBorder()}
	switch name {
	case "hacker":
		p.Primary = color("#166534", "#39FF88")
		p.Secondary = color("#0F766E", "#5EEAD4")
		p.Subtle = color("#86A78C", "#22543D")
		p.Border = lipgloss.NormalBorder()
	case "bauhaus":
		p.Primary = color("#B91C1C", "#FF6767")
		p.Secondary = color("#1D4ED8", "#7AA7FF")
		p.Warning = color("#946000", "#FFD343")
		p.Subtle = color("#555555", "#AAAAAA")
		p.Border = lipgloss.ThickBorder()
	case "simple":
		p.Primary = color("#202020", "#EEEEEE")
		p.Secondary = p.Primary
		p.Muted = color("#555555", "#B0B0B0")
		p.Subtle = color("#AAAAAA", "#666666")
		p.Border = lipgloss.NormalBorder()
	case "swiss":
		p.Primary = color("#C62026", "#FF5A60")
		p.Secondary = color("#202020", "#EEEEEE")
		p.Subtle = color("#AAAAAA", "#606060")
		p.Border = lipgloss.NormalBorder()
	case "dracula":
		p.Primary = color("#7041AD", "#BD93F9")
		p.Secondary = color("#A72E78", "#FF79C6")
		p.Success = color("#187A3D", "#50FA7B")
		p.Warning = color("#856800", "#F1FA8C")
		p.Error = color("#B82424", "#FF5555")
		p.Muted = color("#5D6280", "#A6ACCD")
		p.Subtle = color("#9196AE", "#6272A4")
	}
	return p
}

func Contains(values []string, value string) bool {
	for _, v := range values {
		if v == value {
			return true
		}
	}
	return false
}
