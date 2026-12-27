package export

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/s1ks1/bwenv/v3/internal/activation"
	_ "github.com/s1ks1/bwenv/v3/internal/activation/shell"
	"github.com/s1ks1/bwenv/v3/internal/project"
	"github.com/s1ks1/bwenv/v3/internal/provider"
)

func TestActiveNamesUsesCurrentShellAndProjectSource(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	root, _ = os.Getwd()
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	t.Setenv(lockedVariable, "")
	cfg := project.Config{Version: 1, Provider: "bitwarden", Project: project.Metadata{FolderName: "Fixture", FolderID: "folder-1", Items: []string{"a"}}, Activation: project.Activation{Mode: "shell"}}
	if err := project.Write(".bwenv.toml", cfg); err != nil {
		t.Fatal(err)
	}
	if err := project.SetApproval(root, true); err != nil {
		t.Fatal(err)
	}
	names, err := validatedNames([]provider.Secret{{Key: "Z_TEST", Value: "manifest-secret-sentinel"}, {Key: "A_TEST", Value: ""}, {Key: "Z_TEST", Value: "manifest-last-secret-sentinel"}})
	if err != nil {
		t.Fatal(err)
	}
	source := activation.Source{ProviderSlug: "bitwarden", FolderName: "Fixture", FolderID: "folder-1", ItemIDs: []string{"a"}}
	manifest, err := makeManifest(names, source)
	if err != nil {
		t.Fatal(err)
	}
	decoded, _ := base64.StdEncoding.DecodeString(manifest)
	if strings.Contains(string(decoded), "manifest-secret-sentinel") || strings.Contains(string(decoded), "manifest-last-secret-sentinel") {
		t.Fatal("manifest contains values")
	}
	t.Setenv(manifestVariable, manifest)
	t.Setenv("A_TEST", "")
	t.Setenv("Z_TEST", "last-private")
	t.Setenv("UNRELATED_TEST", "private")
	nested := filepath.Join(root, "nested")
	if err := os.Mkdir(nested, 0700); err != nil {
		t.Fatal(err)
	}
	t.Chdir(nested)
	if got, err := ActiveNames(); err != nil || !reflect.DeepEqual(got, []string{"A_TEST", "Z_TEST"}) {
		t.Fatalf("names = %v, %v", got, err)
	}
	t.Setenv(lockedVariable, "1")
	if _, err := ActiveNames(); err == nil {
		t.Fatal("locked shell listed variables")
	}
	t.Setenv(lockedVariable, "")
	t.Chdir(root)
	source.ItemIDs = nil
	unrelated, err := makeManifest(names, source)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv(manifestVariable, unrelated)
	if _, err := ActiveNames(); err == nil {
		t.Fatal("different explicit export claimed project state")
	}
	t.Setenv(manifestVariable, manifest)
	cfg.Project.Items = []string{"b"}
	if err := project.Write(".bwenv.toml", cfg); err != nil {
		t.Fatal(err)
	}
	if err := project.SetApproval(root, true); err != nil {
		t.Fatal(err)
	}
	if _, err := ActiveNames(); err == nil {
		t.Fatal("changed project listed stale environment")
	}
	fingerprint, err := project.RuntimeFingerprint(root)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(activeManifest{Root: root, Fingerprint: fingerprint, Names: []string{"BW_SESSION"}})
	t.Setenv(manifestVariable, base64.StdEncoding.EncodeToString(data))
	if _, err := ActiveNames(); err == nil {
		t.Fatal("manifest accepted reserved provider credential")
	}
}

func TestInvalidSecretsFailBeforePreviewOrExport(t *testing.T) {
	for _, secret := range []provider.Secret{{Key: "BW_SESSION", Value: "private"}, {Key: "OP_SESSION_account", Value: "private"}, {Key: "_BWENV_ACTIVE", Value: "private"}, {Key: "_bwenv_active_root", Value: "private"}, {Key: "API_KEY", Value: "private\x00value"}} {
		if _, err := validatedNames([]provider.Secret{secret}); err == nil {
			t.Fatalf("invalid secret accepted: %s", secret.Key)
		}
	}
}
