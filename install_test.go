package main

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestPOSIXInstallerChecksNewBinaryInsteadOfOldPATHCopy(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("POSIX installer")
	}
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("sh unavailable")
	}
	archOutput, err := exec.Command("uname", "-m").Output()
	if err != nil {
		t.Fatal(err)
	}
	arch := strings.TrimSpace(string(archOutput))
	switch arch {
	case "x86_64", "amd64":
		arch = "amd64"
	case "aarch64", "arm64":
		arch = "arm64"
	default:
		t.Skip("unsupported installer architecture")
	}
	for _, code := range []int{0, 17} {
		t.Run(fmt.Sprintf("new binary exits %d", code), func(t *testing.T) {
			root := t.TempDir()
			bin := filepath.Join(root, "bin")
			if err := os.Mkdir(bin, 0700); err != nil {
				t.Fatal(err)
			}
			write := func(path, content string, mode os.FileMode) {
				t.Helper()
				if err := os.WriteFile(path, []byte(content), mode); err != nil {
					t.Fatal(err)
				}
			}
			write(filepath.Join(bin, "curl"), `#!/bin/sh
while [ "$#" -gt 0 ]; do
    case "$1" in
        -o) destination="$2"; shift 2 ;;
        *) url="$1"; shift ;;
    esac
done
case "$url" in
    */checksums.txt) cat "$FIXTURE_SUMS" ;;
    *) cp "$FIXTURE_ARCHIVE" "$destination" ;;
esac
`, 0700)
			oldLog, newLog := filepath.Join(root, "old-called"), filepath.Join(root, "new-called")
			write(filepath.Join(bin, "bwenv"), "#!/bin/sh\n: > \"$FIXTURE_OLD_LOG\"\nexit 0\n", 0700)
			archive := filepath.Join(root, "fixture.tar.gz")
			file, err := os.Create(archive)
			if err != nil {
				t.Fatal(err)
			}
			compressed := gzip.NewWriter(file)
			entries := tar.NewWriter(compressed)
			binary := fmt.Sprintf("#!/bin/sh\n[ \"$1\" = version ] || exit 23\n: > \"$FIXTURE_NEW_LOG\"\nexit %d\n", code)
			if err := entries.WriteHeader(&tar.Header{Name: "bwenv", Mode: 0755, Size: int64(len(binary))}); err != nil {
				t.Fatal(err)
			}
			if _, err := entries.Write([]byte(binary)); err != nil {
				t.Fatal(err)
			}
			for _, close := range []func() error{entries.Close, compressed.Close, file.Close} {
				if err := close(); err != nil {
					t.Fatal(err)
				}
			}
			data, err := os.ReadFile(archive)
			if err != nil {
				t.Fatal(err)
			}
			sums := filepath.Join(root, "checksums.txt")
			write(sums, fmt.Sprintf("%x  bwenv-3.1.0-%s-%s.tar.gz\n", sha256.Sum256(data), runtime.GOOS, arch), 0600)
			cmd := exec.Command(sh, "install.sh")
			cmd.Env = append(os.Environ(), "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"), "HOME="+root,
				"BWENV_VERSION=v3.1.0", "BWENV_DIR="+filepath.Join(root, "installed"), "TMPDIR="+root,
				"FIXTURE_ARCHIVE="+archive, "FIXTURE_SUMS="+sums, "FIXTURE_OLD_LOG="+oldLog, "FIXTURE_NEW_LOG="+newLog)
			output, err := cmd.CombinedOutput()
			if (err == nil) != (code == 0) {
				t.Fatalf("installer result: %v\n%s", err, output)
			}
			if _, err := os.Stat(newLog); err != nil {
				t.Fatal("newly installed binary was not checked")
			}
			if _, err := os.Stat(oldLog); !os.IsNotExist(err) {
				t.Fatal("installer checked an older PATH binary")
			}
			if code != 0 && !strings.Contains(string(output), "Installed bwenv could not run") {
				t.Fatalf("missing installation failure: %s", output)
			}
		})
	}
}

func TestInstallerReleaseArchiveURLs(t *testing.T) {
	for _, shell := range []string{"sh", "pwsh"} {
		t.Run(shell, func(t *testing.T) {
			executable, err := exec.LookPath(shell)
			if err != nil || (shell == "sh" && runtime.GOOS == "windows") {
				t.Skip(shell + " unavailable")
			}
			filename, start := "install.sh", "    # Strip 'v' prefix"
			prelude := "VERSION=v3.0.0; PLATFORM=darwin-arm64; GITHUB_REPO=s1ks1/bwenv\n"
			invocation := "printf '%s' \"$DOWNLOAD_URL\""
			expected := "https://github.com/s1ks1/bwenv/releases/download/v3.0.0/bwenv-3.0.0-darwin-arm64.tar.gz"
			args := []string{"-c"}
			if shell == "pwsh" {
				filename, start = "install.ps1", "    # Construct download URL."
				prelude = "$Version='v3.0.0'; $arch='amd64'; $GitHubRepo='s1ks1/bwenv'\n"
				invocation = "[Console]::Write($downloadUrl)"
				expected = "https://github.com/s1ks1/bwenv/releases/download/v3.0.0/bwenv-3.0.0-windows-amd64.zip"
				args = []string{"-NoProfile", "-NonInteractive", "-Command"}
			}
			content, err := os.ReadFile(filename)
			if err != nil {
				t.Fatal(err)
			}
			text := string(content)
			first, last := strings.Index(text, start), strings.Index(text, "    # Create temp directory.")
			if first < 0 || last <= first {
				t.Fatal("installer URL construction missing")
			}
			result, err := exec.Command(executable, append(args, prelude+text[first:last]+invocation)...).CombinedOutput()
			if err != nil || string(result) != expected {
				t.Fatalf("URL=%q want=%q err=%v", result, expected, err)
			}
		})
	}
}

func TestInstallersRequireExactValidChecksum(t *testing.T) {
	archive := filepath.Join(t.TempDir(), "bwenv.zip")
	data := []byte("fixture archive")
	if err := os.WriteFile(archive, data, 0600); err != nil {
		t.Fatal(err)
	}
	digest := fmt.Sprintf("%x", sha256.Sum256(data))
	for _, shell := range []string{"sh", "pwsh"} {
		t.Run(shell, func(t *testing.T) {
			if shell == "sh" && runtime.GOOS == "windows" {
				t.Skip("POSIX installer")
			}
			executable, err := exec.LookPath(shell)
			if err != nil {
				t.Skip(shell + " unavailable")
			}
			filename, start, end := "install.sh", "verify_checksum() {", "# -- Main --"
			prelude := `info() { :; }; success() { :; }; error() { exit 1; }; fetch() { printf '%s\n' "$TEST_CHECKSUMS"; }` + "\n"
			invocation := `verify_checksum "$TEST_ARCHIVE" bwenv.zip v3.0.0` + "\n"
			if shell == "pwsh" {
				filename, start, end = "install.ps1", "function Test-Checksum {", "# -- Add to PATH --"
				prelude = `$ErrorActionPreference='Stop'; function Write-Info {}; function Write-OK {}; function Write-Err { param($Message) throw $Message }; function Invoke-RestMethod { return $env:TEST_CHECKSUMS }` + "\n"
				invocation = `Test-Checksum -FilePath $env:TEST_ARCHIVE -ArchiveName bwenv.zip -Ver v3.0.0` + "\n"
			}
			content, err := os.ReadFile(filename)
			if err != nil {
				t.Fatal(err)
			}
			text := string(content)
			first, last := strings.Index(text, start), strings.Index(text, end)
			if first < 0 || last <= first {
				t.Fatal("installer verification function missing")
			}
			script := prelude + text[first:last] + invocation
			for _, test := range []struct {
				name, sums string
				valid      bool
			}{
				{"valid", digest + "  bwenv.zip", true},
				{"missing", "", false},
				{"suffix is not archive", digest + "  bwenv.zip.sbom.json", false},
				{"duplicate", digest + "  bwenv.zip\n" + digest + "  bwenv.zip", false},
				{"malformed hash", "invalid  bwenv.zip", false},
				{"tampered", strings.Repeat("0", 64) + "  bwenv.zip", false},
			} {
				t.Run(test.name, func(t *testing.T) {
					args := []string{"-c", script}
					if shell == "pwsh" {
						args = []string{"-NoProfile", "-NonInteractive", "-Command", script}
					}
					command := exec.Command(executable, args...)
					command.Env = append(os.Environ(), "TEST_ARCHIVE="+archive, "TEST_CHECKSUMS="+test.sums)
					result, err := command.CombinedOutput()
					if (err == nil) != test.valid {
						t.Fatalf("valid=%v err=%v output=%s", test.valid, err, result)
					}
				})
			}
		})
	}
}
