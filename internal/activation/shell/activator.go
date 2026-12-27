package shell

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/s1ks1/bwenv/v3/internal/activation"
	"github.com/s1ks1/bwenv/v3/internal/project"
	runshell "github.com/s1ks1/bwenv/v3/internal/shell"
)

// Activator is the experimental native-shell activation backend. It needs no
// external tool: the shell loads secrets by evaluating bwenv's output.
type Activator struct{}

func init() { activation.Register(&Activator{}) }

// Name is the activation.mode value that selects this backend.
func (a *Activator) Name() string { return "shell" }

// Available is always true: the backend is pure shell integration.
func (a *Activator) Available() bool { return true }

// EmitsExports reports that activation prints export statements for the shell.
func (a *Activator) EmitsExports() bool { return true }

// Detect reports whether the shell hook is installed in the user's RC file.
func (a *Activator) Detect() activation.Status {
	rc, err := runshell.DetectRC()
	if err != nil {
		return activation.Status{Installed: true, Detail: err.Error()}
	}
	display := runshell.ShortenHomePath(rc)

	content, err := runshell.ReadRCText(rc)
	if err != nil {
		return activation.Status{Installed: true, Detail: "shell hook not installed in " + display}
	}
	if strings.Contains(string(content), hookMarker) {
		return activation.Status{Installed: true, Configured: true, Detail: "shell hook installed in " + display}
	}
	return activation.Status{Installed: true, Detail: "shell hook not installed in " + display}
}

// Render returns the shell hook snippet for the current shell.
func (a *Activator) Render(activation.Config) ([]byte, error) {
	snippet, err := Hook(runshell.CurrentName())
	if err != nil {
		return nil, err
	}
	return []byte(snippet), nil
}

// Install appends the hook to the user's shell RC file. It is idempotent.
func (a *Activator) Install(cfg activation.Config) error {
	snippet, err := Hook(runshell.CurrentName())
	if err != nil {
		return err
	}
	rc, err := runshell.DetectRC()
	if err != nil {
		return err
	}
	display := runshell.ShortenHomePath(rc)

	content, err := runshell.ReadRCText(rc)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("could not read %s: %w", display, err)
	}
	if strings.Contains(string(content), hookMarker) {
		if !strings.Contains(string(content), strings.TrimSpace(snippet)) {
			lines := strings.Split(strings.TrimSpace(snippet), "\n")
			lastLine := "\n" + lines[len(lines)-1] + "\n"
			start := strings.Index(string(content), hookMarker)
			end := strings.Index(string(content)[start:], lastLine)
			if end < 0 {
				return fmt.Errorf("could not safely upgrade the existing bwenv hook in %s", display)
			}
			end += start + len(lastLine)
			updated := string(content[:start]) + strings.TrimSpace(snippet) + "\n" + string(content[end:])
			if err := runshell.WriteRCText(rc, []byte(updated)); err != nil {
				return err
			}
		}

		return activation.WriteProject(cfg, a.Name())
	}

	if err := os.MkdirAll(filepath.Dir(rc), 0755); err != nil {
		return err
	}
	// A standalone wrapper may have been installed before the native hook.
	// The PowerShell hook includes it, so keep one copy in the profile.
	if runshell.CurrentName() == "powershell" {
		content = []byte(strings.ReplaceAll(string(content), strings.TrimSpace(runshell.PowerShellWrapper), ""))
	}
	if err := runshell.WriteRCText(rc, append(content, []byte("\n"+snippet+"\n")...)); err != nil {
		return fmt.Errorf("failed to append the shell hook to %s: %w", display, err)
	}
	return activation.WriteProject(cfg, a.Name())
}

// Remove is a no-op: editing arbitrary RC files to delete lines automatically is
// unsafe. Users remove the hook manually.
func (a *Activator) Remove() error { return nil }

// Resolve reads the canonical project config for the provider source.
func (a *Activator) Resolve() (activation.Source, error) {
	return activation.ResolveFromProjectConfig()
}

// Approval is local machine state and becomes invalid when project sources change.
func (a *Activator) Approve() error   { return project.SetApproval(".bwenv.toml", true) }
func (a *Activator) Unapprove() error { return project.SetApproval(".bwenv.toml", false) }
func (a *Activator) Reload() error    { return nil }
