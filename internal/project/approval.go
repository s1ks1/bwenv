package project

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// Approval is local machine state. Repository changes cannot approve themselves.
type approval struct {
	Fingerprint string
	Allowed     bool
}

func approvalIdentity(path string) (Config, string, string, error) {
	cfg, err := Load(path)
	if err != nil {
		return cfg, "", "", err
	}
	info, err := os.Stat(path)
	if err != nil {
		return cfg, "", "", err
	}
	if info.IsDir() {
		path = filepath.Join(path, ".bwenv.toml")
	}
	path, err = filepath.Abs(path)
	if err != nil {
		return cfg, "", "", err
	}
	path, err = filepath.EvalSymlinks(path)
	if err != nil {
		return cfg, "", "", err
	}
	canonical := cfg
	canonical.Activation.Disabled = false // Legacy denial can be explicitly overridden locally.
	canonical.Project.Items = append([]string(nil), cfg.Project.Items...)
	sort.Strings(canonical.Project.Items)
	data, err := json.Marshal(canonical)
	if err != nil {
		return cfg, "", "", err
	}
	base := os.Getenv("XDG_STATE_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return cfg, "", "", err
		}
		base = filepath.Join(home, ".local", "state")
	}
	record := filepath.Join(base, "bwenv", "approvals", fmt.Sprintf("%x.json", sha256.Sum256([]byte(path))))
	return cfg, record, fmt.Sprintf("%x", sha256.Sum256(data)), nil
}

// SetApproval never changes tracked project metadata or stores secret values.
func SetApproval(path string, allowed bool) error {
	_, record, fingerprint, err := approvalIdentity(path)
	if err != nil {
		return err
	}
	dir := filepath.Dir(record)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	if err := os.Chmod(dir, 0700); err != nil {
		return err
	}
	data, err := json.Marshal(approval{fingerprint, allowed})
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".approval-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), record)
}

// Enabled requires explicit local approval for native and mise activation.
// Legacy direnv projects retain direnv's own trust; local denial still blocks login.
func Enabled(path string) (bool, error) {
	cfg, record, fingerprint, err := approvalIdentity(path)
	if err != nil {
		return false, err
	}
	data, err := os.ReadFile(record)
	if errors.Is(err, os.ErrNotExist) {
		return cfg.Activation.Mode != "shell" && cfg.Activation.Mode != "mise" && !cfg.Activation.Disabled, nil
	}
	if err != nil {
		return false, err
	}
	var saved approval
	if err := json.Unmarshal(data, &saved); err != nil {
		return false, fmt.Errorf("invalid project approval: %w", err)
	}
	return saved.Allowed && saved.Fingerprint == fingerprint, nil
}

// CheckEnabled also supports legacy .envrc-only projects.
func CheckEnabled(path string) error {
	enabled, err := Enabled(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !enabled {
		return fmt.Errorf("project is disabled, changed, or not approved; run bwenv allow")
	}
	return nil
}
