package config

import (
	"os"
	"path/filepath"
	"testing"
)

// isolateConfig points config resolution at a temp XDG dir and clears the
// package-level cache so each test starts from a clean slate.
func isolateConfig(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	Invalidate()
	t.Cleanup(Invalidate)
	return filepath.Join(dir, "bwenv", "config.json")
}

func TestLoadReturnsDefaultsWhenNoFile(t *testing.T) {
	isolateConfig(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if cfg != DefaultConfig() {
		t.Fatalf("Load() = %+v, want defaults %+v", cfg, DefaultConfig())
	}
}

func TestSaveThenLoadRoundTrips(t *testing.T) {
	path := isolateConfig(t)
	want := Config{IconStyle: "unicode", Theme: "nordic", OutputDetail: "normal", ActivationMode: "shell", ShowEmoji: false, ShowDirenvOutput: true, ShowExportSummary: false}

	if err := Save(want); err != nil {
		t.Fatalf("Save() error: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("Save() did not write %s: %v", path, err)
	}

	Invalidate()
	got, err := Load()
	if err != nil {
		t.Fatalf("Load() after Save() error: %v", err)
	}
	if got != want {
		t.Fatalf("round trip = %+v, want %+v", got, want)
	}
}

func TestLoadRejectsCorruptFile(t *testing.T) {
	path := isolateConfig(t)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := Load(); err == nil {
		t.Fatal("Load() accepted a corrupt config file")
	}
}

func TestResetRestoresDefaults(t *testing.T) {
	isolateConfig(t)
	if err := Save(Config{ShowEmoji: false}); err != nil {
		t.Fatalf("Save() error: %v", err)
	}

	if err := Reset(); err != nil {
		t.Fatalf("Reset() error: %v", err)
	}

	Invalidate()
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() after Reset() error: %v", err)
	}
	if cfg != DefaultConfig() {
		t.Fatalf("after Reset() = %+v, want defaults %+v", cfg, DefaultConfig())
	}
}

func TestLegacyConfigGetsNativeDefaultAndRejectsUnknownMode(t *testing.T) {
	path := isolateConfig(t)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"show_emoji":false}`), 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load()
	if err != nil || cfg.ActivationMode != "shell" || cfg.ShowEmoji || cfg.Theme != "nordic" || cfg.OutputDetail != "detailed" {
		t.Fatalf("legacy preferences: %+v, %v", cfg, err)
	}
	for _, mode := range []string{"shell", "direnv", "mise"} {
		cfg.ActivationMode = mode
		if err := Save(cfg); err != nil {
			t.Fatal(err)
		}
		Invalidate()
		got, err := Load()
		if err != nil || got.ActivationMode != mode {
			t.Fatalf("saved mode %s: %+v, %v", mode, got, err)
		}
	}
	cfg.ActivationMode = "unknown"
	if err := Save(cfg); err == nil {
		t.Fatal("unknown hook accepted")
	}
}

func TestAppearancePreferencesPreserveLegacyFlagsAndRejectInvalidValues(t *testing.T) {
	path := isolateConfig(t)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"show_export_summary":false,"show_direnv_output":true}`), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load()
	if err != nil || cfg.ShowExportSummary || !cfg.ShowDirenvOutput || cfg.Theme != "nordic" || cfg.OutputDetail != "detailed" {
		t.Fatalf("legacy preferences: %+v, %v", cfg, err)
	}
	cfg.Theme, cfg.OutputDetail = "dracula", "quiet"
	if err := Save(cfg); err != nil {
		t.Fatal(err)
	}
	got, err := Load()
	if err != nil || got != cfg {
		t.Fatalf("appearance preferences: %+v, %v", got, err)
	}
	for _, data := range []string{`{"theme":"unknown"}`, `{"output_detail":"unknown"}`} {
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		Invalidate()
		if _, err := Load(); err == nil {
			t.Fatalf("accepted invalid preferences: %s", data)
		}
	}
}

func TestDefaultDetailAndSavedPresentation(t *testing.T) {
	isolateConfig(t)
	if cfg := DefaultConfig(); cfg.OutputDetail != "detailed" || cfg.IconStyle != "unicode" {
		t.Fatalf("defaults: %+v", cfg)
	}
	for _, detail := range []string{"quiet", "normal", "detailed"} {
		for _, style := range []string{"unicode", "emoji", "nerd", "none"} {
			cfg := DefaultConfig()
			cfg.OutputDetail, cfg.IconStyle = detail, style
			if err := Save(cfg); err != nil {
				t.Fatal(err)
			}
			Invalidate()
			got, err := Load()
			if err != nil || got != cfg {
				t.Fatalf("saved preferences changed: %+v, %v", got, err)
			}
			if (got.Icon("lock") == "") != (detail == "quiet" || style == "none") {
				t.Fatalf("incorrect icon opt-out: %+v", got)
			}
		}
	}
	cfg := DefaultConfig()
	cfg.IconStyle = "unknown"
	if err := Save(cfg); err == nil {
		t.Fatal("unknown icon style accepted")
	}
	cfg.IconStyle, cfg.ShowEmoji = "nerd", false
	if cfg.Icon("lock") != "" {
		t.Fatal("legacy icon opt-out lost")
	}
}
