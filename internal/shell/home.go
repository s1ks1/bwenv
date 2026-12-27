package shell

import (
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// ShortenHomePath replaces the user's home directory prefix with "~" for
// compact display. The returned path always uses forward slashes.
func ShortenHomePath(path string) string {
	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}
	if path == home {
		return "~"
	}
	if strings.HasPrefix(path, home) {
		return filepath.ToSlash("~" + path[len(home):])
	}
	return path
}

// DetectRC returns the current integration's profile, falling back to SHELL.
// PowerShell reports its actual host profile through the wrapper context.
func DetectRC() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("could not determine home directory: %w", err)
	}

	shellName := CurrentName()
	switch shellName {
	case "powershell", "pwsh", "pwsh.exe", "powershell.exe":
		if profile := os.Getenv("_BWENV_PROFILE"); filepath.IsAbs(profile) {
			return profile, nil
		}
		// Before the wrapper is loaded, ask PowerShell for its profile instead
		// of assuming Documents lives under HOME (OneDrive/redirection).
		command := "pwsh"
		if runtime.GOOS == "windows" {
			command = "powershell.exe"
		}
		out, err := exec.Command(command, "-NoLogo", "-NoProfile", "-NonInteractive", "-Command", "[Console]::Write([Convert]::ToBase64String([Text.Encoding]::UTF8.GetBytes($PROFILE)))").Output()
		if err == nil {
			decoded, decodeErr := base64.StdEncoding.DecodeString(strings.TrimSpace(string(out)))
			if decodeErr == nil && filepath.IsAbs(string(decoded)) {
				return string(decoded), nil
			}
		}
		return "", fmt.Errorf("could not locate PowerShell profile; load 'bwenv hook powershell | Out-String | Invoke-Expression' first")
	case "zsh":
		return filepath.Join(home, ".zshrc"), nil
	case "bash":
		// On macOS, .bash_profile is preferred over .bashrc for login shells.
		if runtime.GOOS == "darwin" {
			profile := filepath.Join(home, ".bash_profile")
			if _, err := os.Stat(profile); err == nil {
				return profile, nil
			}
		}
		return filepath.Join(home, ".bashrc"), nil
	case "fish":
		return filepath.Join(home, ".config", "fish", "config.fish"), nil
	default:
		// Fallback: zshrc (default on macOS), then bashrc.
		if runtime.GOOS == "darwin" {
			return filepath.Join(home, ".zshrc"), nil
		}
		return filepath.Join(home, ".bashrc"), nil
	}
}
