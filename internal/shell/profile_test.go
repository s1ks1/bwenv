package shell

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf16"
)

func TestPowerShellProfilePreservesUserContent(t *testing.T) {
	t.Setenv("_BWENV_SHELL", "powershell")
	for _, encoding := range []string{"utf8", "utf8bom", "utf16le", "utf16be"} {
		t.Run(encoding, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "redirected Documents", "custom profile.ps1")
			t.Setenv("_BWENV_PROFILE", path)
			if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
				t.Fatal(err)
			}
			original := "# profil žć 🔑\r\nfunction prompt { 'moja tema> ' }\r\n"
			raw := []byte(original)
			switch encoding {
			case "utf8bom":
				raw = append([]byte{0xef, 0xbb, 0xbf}, raw...)
			case "utf16le", "utf16be":
				var order binary.ByteOrder = binary.LittleEndian
				bom := []byte{0xff, 0xfe}
				if encoding == "utf16be" {
					order, bom = binary.BigEndian, []byte{0xfe, 0xff}
				}
				var buf bytes.Buffer
				buf.Write(bom)
				for _, unit := range utf16.Encode([]rune(original)) {
					_ = binary.Write(&buf, order, unit)
				}
				raw = buf.Bytes()
			}
			if err := os.WriteFile(path, raw, 0600); err != nil {
				t.Fatal(err)
			}
			if got, err := DetectRC(); err != nil || got != path {
				t.Fatalf("profile = %s, %v", got, err)
			}
			if installed, _, err := InstallWrapper(); err != nil || !installed {
				t.Fatalf("install = %v, %v", installed, err)
			}
			first, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if installed, _, err := InstallWrapper(); err != nil || installed {
				t.Fatalf("repeat = %v, %v", installed, err)
			}
			second, _ := os.ReadFile(path)
			if !bytes.Equal(first, second) {
				t.Fatal("repeat installation changed profile")
			}
			decoded, gotEncoding, err := decodeProfile(first)
			wantEncoding := encoding
			if encoding == "utf8" {
				wantEncoding = ""
			}
			if err != nil || gotEncoding != wantEncoding || !bytes.HasPrefix(decoded, []byte(original)) {
				t.Fatalf("user content or encoding changed: %q, %v", gotEncoding, err)
			}
			if bytes.Contains(bytes.ReplaceAll(decoded, []byte("\r\n"), nil), []byte("\n")) {
				t.Fatal("line ending convention changed")
			}
		})
	}
}

func TestNewPowerShellProfileAndUnsafeExistingProfile(t *testing.T) {
	t.Setenv("_BWENV_SHELL", "pwsh")
	path := filepath.Join(t.TempDir(), "PowerShell", "profile.ps1")
	t.Setenv("_BWENV_PROFILE", path)
	if _, _, err := InstallWrapper(); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil || !bytes.HasPrefix(raw, []byte{0xef, 0xbb, 0xbf}) {
		t.Fatal("new profile needs UTF-8 BOM for Windows PS")
	}
	for _, raw := range [][]byte{[]byte("# bwenv shell wrapper - customized\n"), {0xff, 0xfe, 0x12}, {0xff, 0xfe, 0x00, 0xd8}, {0xfe, 0xff, 0xdc, 0x00}} {
		if err := os.WriteFile(path, raw, 0600); err != nil {
			t.Fatal(err)
		}
		if _, _, err := InstallWrapper(); err == nil {
			t.Fatal("unsafe existing profile was overwritten")
		}
		got, _ := os.ReadFile(path)
		if !bytes.Equal(got, raw) {
			t.Fatal("error modified existing profile")
		}
	}
	if got := SourceCommand(path); got != ". $PROFILE" {
		t.Fatal(got)
	}
	t.Setenv("_BWENV_SHELL", "bash")
	if got := SourceCommand("~/dir with spaces/rc"); !strings.HasPrefix(got, "source ~/") {
		t.Fatal("tilde expansion lost: " + got)
	}
}
