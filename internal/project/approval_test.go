package project

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestApprovalIsLocalAndBoundToSourceAndPath(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	root := t.TempDir()
	path := filepath.Join(root, ".bwenv.toml")
	cfg := Config{Version: 1, Provider: "bitwarden", Project: Metadata{FolderName: "Fixture", FolderID: "folder-1", Items: []string{"b", "a"}}, Activation: Activation{Mode: "shell"}}
	if err := Write(path, cfg); err != nil {
		t.Fatal(err)
	}
	original, _ := os.ReadFile(path)
	if err := CheckEnabled(root); err == nil {
		t.Fatal("new native project trusted itself")
	}
	if err := SetApproval(root, true); err != nil {
		t.Fatal(err)
	}
	if err := CheckEnabled(root); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(path); !bytes.Equal(data, original) {
		t.Fatal("approval modified repository config")
	}
	_, record, _, err := approvalIdentity(root)
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(record)
	if err != nil {
		t.Fatal(err)
	}
	// Windows reports writable mode bits rather than POSIX owner permissions.
	// Continue checking approval identity and invalidation on every platform.
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0600 {
		t.Fatalf("approval permissions: %v", info.Mode().Perm())
	}
	alias := filepath.Join(t.TempDir(), "alias")
	if err := os.Symlink(root, alias); err != nil {
		t.Fatal(err)
	}
	if err := CheckEnabled(alias); err != nil {
		t.Fatalf("same canonical path: %v", err)
	}
	other := t.TempDir()
	if err := Write(filepath.Join(other, ".bwenv.toml"), cfg); err != nil {
		t.Fatal(err)
	}
	if err := CheckEnabled(other); err == nil {
		t.Fatal("copied project inherited approval")
	}
	cfg.Project.Items = []string{"a", "b"}
	if err := Write(path, cfg); err != nil {
		t.Fatal(err)
	}
	if err := CheckEnabled(root); err != nil {
		t.Fatalf("ordering changed semantic identity: %v", err)
	}
	cfg.Project.Items = []string{"a"}
	if err := Write(path, cfg); err != nil {
		t.Fatal(err)
	}
	if err := CheckEnabled(root); err == nil {
		t.Fatal("changed selection retained approval")
	}
	if err := SetApproval(root, true); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(path)
	if err := SetApproval(root, false); err != nil {
		t.Fatal(err)
	}
	if err := CheckEnabled(root); err == nil {
		t.Fatal("denied project remains enabled")
	}
	if data, _ := os.ReadFile(path); !bytes.Equal(data, before) {
		t.Fatal("denial modified repository config")
	}
}

func TestApprovalBackendCompatibility(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	for _, mode := range []string{"shell", "mise", "direnv"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			cfg := Config{Version: 1, Provider: "bitwarden", Project: Metadata{FolderName: "Fixture"}, Activation: Activation{Mode: mode}}
			path := filepath.Join(root, ".bwenv.toml")
			if err := Write(path, cfg); err != nil {
				t.Fatal(err)
			}
			enabled, err := Enabled(root)
			if err != nil || enabled != (mode == "direnv") {
				t.Fatalf("enabled = %v, %v", enabled, err)
			}
			cfg.Activation.Disabled = true
			if err := Write(path, cfg); err != nil {
				t.Fatal(err)
			}
			if err := CheckEnabled(root); err == nil {
				t.Fatal("legacy disabled flag ignored")
			}
			if err := SetApproval(root, true); err != nil {
				t.Fatal(err)
			}
			if err := CheckEnabled(root); err != nil {
				t.Fatalf("explicit approval should override legacy denial: %v", err)
			}
		})
	}
}
