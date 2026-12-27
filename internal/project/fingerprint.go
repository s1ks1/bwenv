package project

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
)

// RuntimeFingerprint identifies the exact source loaded by a shell hook.
func RuntimeFingerprint(root string) (string, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(filepath.Join(root, ".bwenv.toml"))
	if os.IsNotExist(err) {
		data, err = os.ReadFile(filepath.Join(root, ".envrc"))
	}
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s:%x", root, sha256.Sum256(data)), nil
}
