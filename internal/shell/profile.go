package shell

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"unicode/utf16"
)

// ReadRCText decodes PowerShell profiles without losing their BOM or line
// ending convention on the subsequent write. UTF-16 is common in Windows PS.
func ReadRCText(path string) ([]byte, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	text, _, err := decodeProfile(raw)
	return bytes.ReplaceAll(text, []byte("\r\n"), []byte("\n")), err
}

func decodeProfile(raw []byte) ([]byte, string, error) {
	if bytes.HasPrefix(raw, []byte{0xef, 0xbb, 0xbf}) {
		return raw[3:], "utf8bom", nil
	}
	if bytes.HasPrefix(raw, []byte{0xff, 0xfe}) || bytes.HasPrefix(raw, []byte{0xfe, 0xff}) {
		if len(raw)%2 != 0 {
			return nil, "", fmt.Errorf("invalid UTF-16 PowerShell profile; repair it before installing the hook")
		}
		var order binary.ByteOrder = binary.LittleEndian
		encoding := "utf16le"
		if raw[0] == 0xfe {
			order, encoding = binary.BigEndian, "utf16be"
		}
		units := make([]uint16, (len(raw)-2)/2)
		for i := range units {
			units[i] = order.Uint16(raw[2+i*2:])
		}
		for i := 0; i < len(units); i++ {
			if units[i] >= 0xd800 && units[i] <= 0xdbff {
				if i+1 >= len(units) || units[i+1] < 0xdc00 || units[i+1] > 0xdfff {
					return nil, "", fmt.Errorf("invalid UTF-16 PowerShell profile; repair it before installing the hook")
				}
				i++
			} else if units[i] >= 0xdc00 && units[i] <= 0xdfff {
				return nil, "", fmt.Errorf("invalid UTF-16 PowerShell profile; repair it before installing the hook")
			}
		}
		return []byte(string(utf16.Decode(units))), encoding, nil
	}
	return raw, "", nil
}

// WriteRCText preserves an existing profile's encoding and permissions. New
// PowerShell profiles use a UTF-8 BOM so Windows PowerShell reads Unicode too.
func WriteRCText(path string, text []byte) error {
	raw, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	old, encoding, err := decodeProfile(raw)
	if err != nil {
		return err
	}
	mode := os.FileMode(0644)
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}
	if bytes.Contains(old, []byte("\r\n")) {
		text = bytes.ReplaceAll(text, []byte("\n"), []byte("\r\n"))
	}
	switch encoding {
	case "utf16le", "utf16be":
		var order binary.ByteOrder = binary.LittleEndian
		bom := []byte{0xff, 0xfe}
		if encoding == "utf16be" {
			order, bom = binary.BigEndian, []byte{0xfe, 0xff}
		}
		units := utf16.Encode([]rune(string(text)))
		encoded := make([]byte, 2+len(units)*2)
		copy(encoded, bom)
		for i, unit := range units {
			order.PutUint16(encoded[2+i*2:], unit)
		}
		text = encoded
	case "utf8bom":
		text = append([]byte{0xef, 0xbb, 0xbf}, text...)
	default:
		if len(raw) == 0 && CurrentName() == "powershell" {
			text = append([]byte{0xef, 0xbb, 0xbf}, text...)
		}
	}
	return os.WriteFile(path, text, mode)
}
