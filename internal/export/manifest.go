package export

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"

	"github.com/s1ks1/bwenv/v3/internal/activation"
	"github.com/s1ks1/bwenv/v3/internal/project"
)

const manifestVariable = "_BWENV_ACTIVE"

// The manifest contains only names, never secret values or provider tokens.
type activeManifest struct {
	Root        string
	Names       []string
	Fingerprint string
}

func makeManifest(names []string, source activation.Source) (string, error) {
	root, err := os.Getwd()
	if err != nil {
		return "", err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return "", err
	}
	m := activeManifest{Root: root, Names: names}
	// Explicit exports may read a different source while inside a project.
	// Such an export must not claim to be that project's loaded environment.
	if backend, err := activation.ForProject(); err == nil {
		if configured, err := backend.Resolve(); err == nil && sameSource(configured, source) {
			m.Fingerprint, _ = project.RuntimeFingerprint(root)
		}
	}
	data, err := json.Marshal(m)
	return base64.StdEncoding.EncodeToString(data), err
}

func sameSource(a, b activation.Source) bool {
	if a.ProviderSlug != b.ProviderSlug {
		return false
	}
	if a.FolderID != "" {
		if a.FolderID != b.FolderID {
			return false
		}
	} else if a.FolderName != b.FolderName {
		return false
	}
	x, y := slices.Clone(a.ItemIDs), slices.Clone(b.ItemIDs)
	slices.Sort(x)
	slices.Sort(y)
	return slices.Equal(slices.Compact(x), slices.Compact(y))
}

// ActiveNames reads the current shell only. A disk cache cannot prove that a
// variable is loaded, and listing must never authenticate or fetch secrets.
func ActiveNames() ([]string, error) {
	root, err := project.FindRoot(".")
	if err != nil {
		return nil, err
	}
	if root == "" {
		return nil, fmt.Errorf("no project found; run bwenv init")
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return nil, err
	}
	if err := project.CheckEnabled(root); err != nil {
		return nil, err
	}
	if os.Getenv(lockedVariable) != "" {
		return nil, fmt.Errorf("shell is locked; run bwenv login")
	}
	data, err := base64.StdEncoding.DecodeString(os.Getenv(manifestVariable))
	var m activeManifest
	if err != nil || json.Unmarshal(data, &m) != nil || m.Root != root {
		return nil, fmt.Errorf("variables are not loaded in this shell; run bwenv login")
	}
	fingerprint, err := project.RuntimeFingerprint(root)
	if err != nil || m.Fingerprint != fingerprint {
		return nil, fmt.Errorf("project source changed; run bwenv login")
	}
	seen := map[string]bool{}
	var names []string
	for _, name := range m.Names {
		if !validName(name) {
			return nil, fmt.Errorf("invalid runtime manifest; run bwenv login")
		}
		if _, exists := os.LookupEnv(name); exists && !seen[name] {
			names = append(names, name)
			seen[name] = true
		}
	}
	sort.Strings(names)
	return names, nil
}
