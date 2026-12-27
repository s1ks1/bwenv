package export

import (
	"encoding/base64"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/s1ks1/bwenv/v3/internal/activation"
	"github.com/s1ks1/bwenv/v3/internal/provider"
)

func TestEnvironmentStatePreservesOriginalAndRejectsTampering(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("API_KEY", "original ' \\ value\nnext line")
	encoded, err := rememberState([]provider.Secret{{Key: "API_KEY"}, {Key: "UNSET_TEST_KEY"}})
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv(stateVariable, encoded)
	t.Setenv("API_KEY", "project value")
	again, err := rememberState([]provider.Secret{{Key: "API_KEY"}})
	if err != nil || again != encoded {
		t.Fatalf("re-activation overwrote original state: %v", err)
	}
	state, err := decodeState(encoded)
	if err != nil || *state.Values["API_KEY"] != "original ' \\ value\nnext line" || state.Values["UNSET_TEST_KEY"] != nil {
		t.Fatalf("incorrect state: %v", err)
	}
	for _, data := range []string{`null`, `{}`, `{"Root":"/tmp","Values":{"API_KEY":"fixture\u0000bad"}}`, `{"Root":"/tmp","Values":{"BAD;touch injected":null}}`} {
		encoded := base64.StdEncoding.EncodeToString([]byte(data))
		stdout, _, err := stabilityCaptureOutput(t, func() error { _, err := restoreState(encoded, "bash"); return err })
		if err == nil || stdout != "" {
			t.Fatal("tampered state emitted executable output")
		}
	}
	if err := os.WriteFile(".bwenv_vars", []byte("API_KEY\nBAD;touch injected\n$(touch injected)\n"), 0600); err != nil {
		t.Fatal(err)
	}
	names := loadCachedVarNames()
	if len(names) != 1 || names[0] != "API_KEY" {
		t.Fatalf("unsafe cached names: %v", names)
	}
}

func TestPowerShellEmptyValueCompatibility(t *testing.T) {
	for _, version := range []string{"5.1.19041", "7.4.8", "7.5.4", "8.0.0", "invalid", ""} {
		t.Run(version, func(t *testing.T) {
			t.Setenv("_BWENV_PS_VERSION", version)
			guard, err := powerShellValueGuard([]string{"nonempty", ""}, "powershell")
			wantError := version == "5.1.19041" || version == "7.4.8" || version == "invalid"
			if (err != nil) != wantError {
				t.Fatalf("guard = %q, %v", guard, err)
			}
			if version == "" && !strings.Contains(guard, "$PSVersionTable") {
				t.Fatal("raw output lacks runtime guard")
			}
			if _, err := powerShellValueGuard([]string{"normal"}, "powershell"); err != nil {
				t.Fatal(err)
			}
			if guard, err := powerShellValueGuard([]string{""}, "bash"); guard != "" || err != nil {
				t.Fatal("POSIX output was affected")
			}
		})
	}
}

func TestWindowsEnvironmentNames(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows case-insensitive environment")
	}
	for _, name := range []string{"bw_session", "op_session_example", "Op_Service_Account_Token", "_BwEnV_state"} {
		if validName(name) {
			t.Fatalf("reserved name accepted: %s", name)
		}
	}
	if environmentKey("api-key") != "API_KEY" {
		t.Fatal("Windows keys must be canonical")
	}
	encoded := base64.StdEncoding.EncodeToString([]byte(`{"Root":"C:/project","Values":{"KEY":null,"key":null}}`))
	if _, err := decodeState(encoded); err == nil {
		t.Fatal("case-insensitive duplicate state accepted")
	}
}

func TestDiskNamesCannotExecuteThroughEval(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX shell execution; PowerShell lifecycle covers Windows")
	}
	t.Setenv("_BWENV_SHELL", "bash")
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("requires bash")
	}
	t.Chdir(t.TempDir())
	activation.Register(&stubBackend{})
	if err := os.WriteFile(".bwenv.toml", []byte(stubProjectConfig), 0600); err != nil {
		t.Fatal(err)
	}
	sentinel := filepath.Join(t.TempDir(), "injected")
	for _, filename := range []string{".bwenv_vars", ".envrc"} {
		content := "GOOD\nBW_SESSION\nBAD;touch " + sentinel + "\n$(touch " + sentinel + ")\n"
		if filename == ".envrc" {
			os.Remove(".bwenv_vars")
			content = "export GOOD='value'\nexport BW_SESSION='session'\nexport BAD;touch " + sentinel + "=value\nexport $(touch " + sentinel + ")=value\n"
		}
		if err := os.WriteFile(filename, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
		stdout, _, err := stabilityCaptureOutput(t, func() error { _, err := DisallowAndUnset(); return err })
		if err != nil || strings.Contains(stdout, "touch") {
			t.Fatalf("unsafe unset output from %s: %q %v", filename, stdout, err)
		}
		script := "export GOOD=value BW_SESSION=fixture\n" + stdout + "[ -z \"${GOOD+x}\" ] && [ \"$BW_SESSION\" = fixture ] && [ ! -e \"$1\" ]"
		if output, err := exec.Command(bash, "-c", script, "bash", sentinel).CombinedOutput(); err != nil {
			t.Fatalf("eval validation: %v %s", err, output)
		}
	}
}
