package shell

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// DetectName accepts both the executable name and the public dialect name.
func DetectName(path string) string {
	name := strings.TrimSuffix(strings.ToLower(filepath.Base(strings.ReplaceAll(path, "\\", "/"))), ".exe")
	switch name {
	case "pwsh", "powershell":
		return "powershell"
	case "bash", "zsh", "fish":
		return name
	}
	if runtime.GOOS == "windows" {
		return "powershell"
	}
	return "zsh"
}

// CurrentName honors the context passed by the parent-shell integration.
// SHELL alone describes the login shell, which may differ from the live shell.
func CurrentName() string {
	if name := os.Getenv("_BWENV_SHELL"); name != "" {
		return DetectName(name)
	}
	return DetectName(os.Getenv("SHELL"))
}

// SourceCommand returns an instruction, not executable output.
func SourceCommand(path string) string {
	if CurrentName() == "powershell" {
		return ". $PROFILE"
	}
	if strings.HasPrefix(path, "~/") {
		return "source ~/" + Quote(strings.TrimPrefix(path, "~/"))
	}
	return "source " + Quote(path)
}
