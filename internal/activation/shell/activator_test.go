package shell

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/s1ks1/bwenv/v3/internal/activation"
	"github.com/s1ks1/bwenv/v3/internal/project"
	runshell "github.com/s1ks1/bwenv/v3/internal/shell"
)

func TestActivatorBasics(t *testing.T) {
	a := &Activator{}
	if a.Name() != "shell" {
		t.Fatalf("Name() = %q, want shell", a.Name())
	}
	if !a.Available() {
		t.Fatal("Available() should be true")
	}
	if !a.EmitsExports() {
		t.Fatal("shell backend must report EmitsExports")
	}

	content, err := a.Render(activation.Config{})
	if err != nil {
		t.Fatalf("Render() error: %v", err)
	}
	if !strings.Contains(string(content), hookMarker) {
		t.Fatal("Render() missing the hook marker")
	}

	got, err := activation.Get("shell")
	if err != nil || got.Name() != "shell" {
		t.Fatalf("shell backend not registered: %v", err)
	}
}

func TestPowerShellProfileInstallAndUpgrade(t *testing.T) {
	t.Setenv("_BWENV_SHELL", "powershell")
	rc := filepath.Join(t.TempDir(), "Documents žć", "PowerShell", "profile.ps1")
	t.Setenv("_BWENV_PROFILE", rc)
	chdir(t, t.TempDir())
	if _, _, err := runshell.InstallWrapper(); err != nil {
		t.Fatal(err)
	}
	a := &Activator{}
	cfg := activation.Config{ProviderSlug: "bitwarden", FolderName: "Team", FolderID: "folder-1"}
	if err := a.Install(cfg); err != nil {
		t.Fatal(err)
	}
	text, err := runshell.ReadRCText(rc)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(text), "function global:bwenv {") != 1 {
		t.Fatal("standalone wrapper duplicated")
	}
	// Simulate an older generated hook with unrelated content around it.
	old := "# custom theme žć\n" + strings.Replace(string(text), "# bwenv root returns", "# old bwenv root returns", 1) + "# trailing user configuration\n"
	if err := runshell.WriteRCText(rc, []byte(old)); err != nil {
		t.Fatal(err)
	}
	if err := a.Install(cfg); err != nil {
		t.Fatal(err)
	}
	first, _ := os.ReadFile(rc)
	if err := a.Install(cfg); err != nil {
		t.Fatal(err)
	}
	second, _ := os.ReadFile(rc)
	if string(first) != string(second) {
		t.Fatal("repeat installation modified profile")
	}
	text, _ = runshell.ReadRCText(rc)
	if strings.Count(string(text), hookMarker) != 1 || !strings.Contains(string(text), "# custom theme žć") || !strings.Contains(string(text), "# trailing user configuration") || strings.Contains(string(text), "# old bwenv") {
		t.Fatal("upgrade lost custom content or retained old hook")
	}
	if !a.Detect().Configured {
		t.Fatal("PowerShell hook not detected")
	}
}

func TestInstallIsIdempotentAndDetectable(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("RC discovery is HOME-based and Unix-specific")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("SHELL", "/bin/zsh")
	chdir(t, t.TempDir())
	a := &Activator{}
	cfg := activation.Config{ProviderSlug: "bitwarden", FolderName: "Team", FolderID: "folder-1"}

	if err := a.Install(cfg); err != nil {
		t.Fatalf("Install() error: %v", err)
	}
	if err := a.Install(cfg); err != nil {
		t.Fatalf("second Install() error: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(home, ".zshrc"))
	if err != nil {
		t.Fatalf("read rc: %v", err)
	}
	if n := strings.Count(string(data), hookMarker); n != 1 {
		t.Fatalf("hook installed %d times, want 1", n)
	}
	if st := a.Detect(); !st.Configured {
		t.Fatalf("Detect() = %+v, want Configured", st)
	}
	projectConfig, err := project.Load(".bwenv.toml")
	if err != nil {
		t.Fatalf("project config missing: %v", err)
	}
	if projectConfig.Activation.Mode != "shell" || projectConfig.Project.FolderID != "folder-1" {
		t.Fatalf("project config = %+v, want canonical shell config", projectConfig)
	}
}

func TestResolveReadsProjectConfig(t *testing.T) {
	dir := t.TempDir()
	chdir(t, dir)

	cfg := project.Config{
		Version:    project.ConfigVersion,
		Provider:   "bitwarden",
		Project:    project.Metadata{FolderID: "folder-1", FolderName: "Team", Items: []string{"i1"}},
		Activation: project.Activation{Mode: "shell"},
	}
	if err := project.Write(".bwenv.toml", cfg); err != nil {
		t.Fatalf("write project: %v", err)
	}

	src, err := (&Activator{}).Resolve()
	if err != nil {
		t.Fatalf("Resolve() error: %v", err)
	}
	if src.ProviderSlug != "bitwarden" || src.FolderName != "Team" || src.FolderID != "folder-1" || len(src.ItemIDs) != 1 {
		t.Fatalf("Resolve() = %+v", src)
	}
}

func chdir(t *testing.T, dir string) {
	t.Helper()
	orig, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(orig) })
}
