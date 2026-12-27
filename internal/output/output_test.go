package output

import (
	"errors"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"github.com/s1ks1/bwenv/v3/internal/appearance"
	"github.com/s1ks1/bwenv/v3/internal/config"
)

func TestOutputDetailKeepsRequiredMessages(t *testing.T) {
	profile := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(profile) })
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	config.Invalidate()
	t.Cleanup(config.Invalidate)
	for _, detail := range []string{"quiet", "normal", "detailed"} {
		for _, style := range appearance.IconStyles {
			t.Run(detail+"/"+style, func(t *testing.T) {
				cfg := config.DefaultConfig()
				cfg.OutputDetail, cfg.IconStyle = detail, style
				if err := config.Save(cfg); err != nil {
					t.Fatal(err)
				}
				r, w, err := os.Pipe()
				if err != nil {
					t.Fatal(err)
				}
				previous := os.Stderr
				os.Stderr = w
				Success("completed")
				Detail("extra context")
				Info("Next: bwenv login")
				Warning("action needed")
				Error("operation failed", errors.New("reason\nsecond line"))
				os.Stderr = previous
				w.Close()
				data, _ := io.ReadAll(r)
				r.Close()
				got := string(data)
				if detail == "quiet" && (strings.Contains(got, "\x1b[") || strings.Contains(got, "  ") || strings.Contains(got, "·")) {
					t.Fatalf("quiet output has decoration: %q", got)
				}
				if strings.Contains(got, "completed") != (detail != "quiet") || strings.Contains(got, "extra context") != (detail == "detailed") {
					t.Fatalf("unexpected %s output: %s", detail, got)
				}
				for _, required := range []string{"Next: bwenv login", "action needed", "operation failed: reason second line"} {
					if !strings.Contains(got, required) {
						t.Fatalf("%s hid required message %q: %s", detail, required, got)
					}
				}
				for _, name := range []string{"info", "warning", "error"} {
					icon := appearance.Icon(style, name)
					if icon != "" && strings.Contains(got, icon) != (detail != "quiet") {
						t.Fatalf("unexpected %s icon in %s/%s: %q", name, detail, style, got)
					}
				}
			})
		}
	}
}
