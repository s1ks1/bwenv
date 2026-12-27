package export

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"sort"
	"strconv"
	"strings"

	"github.com/s1ks1/bwenv/v3/internal/provider"
	"github.com/s1ks1/bwenv/v3/internal/shell"
)

const stateVariable = "_BWENV_STATE"
const lockedVariable = "_BWENV_LOCKED"

type environmentState struct {
	Root   string
	Values map[string]*string
}

func currentShell() string { return shell.CurrentName() }

func validateShell(name string) error {
	if name != "bash" && name != "zsh" && name != "fish" && name != "powershell" && name != "pwsh" {
		return fmt.Errorf("unsupported shell %q", name)
	}
	return nil
}

func validName(name string) bool {
	if runtime.GOOS == "windows" {
		name = strings.ToUpper(name)
	}
	return name != "BW_SESSION" && name != "OP_SESSION" && name != "OP_SERVICE_ACCOUNT_TOKEN" && !strings.HasPrefix(name, "OP_SESSION_") && name != "" && shell.SanitizeKey(name) == name && !strings.HasPrefix(name, "_BWENV_") && !strings.HasPrefix(name, "_bwenv_")
}

func assignment(name, value, shellName string) string {
	if shellName == "powershell" || shellName == "pwsh" {
		// ASCII-only code survives Windows PowerShell's native stdout decoding;
		// the decoded UTF-8 value is data and is never parsed as PowerShell.
		return fmt.Sprintf("[Environment]::SetEnvironmentVariable('%s',[Text.Encoding]::UTF8.GetString([Convert]::FromBase64String('%s')),'Process')\n", name, base64.StdEncoding.EncodeToString([]byte(value)))
	}
	if shellName == "fish" {
		quoted := "'" + strings.ReplaceAll(strings.ReplaceAll(value, "\\", "\\\\"), "'", "\\'") + "'"
		return fmt.Sprintf("set -gx %s %s\n", name, quoted)
	}
	return fmt.Sprintf("export %s=%s\n", name, shell.Quote(value))
}

func unassignment(name, shellName string) string {
	if shellName == "powershell" || shellName == "pwsh" {
		return fmt.Sprintf("Remove-Item -LiteralPath 'Env:%s' -ErrorAction SilentlyContinue\n", name)
	}
	if shellName == "fish" {
		return "set -e " + name + "\n"
	}
	return "unset " + name + "\n"
}

// Older PowerShell versions remove empty environment values. Reject such a
// load before emitting any assignments instead of silently changing its meaning.
func powerShellValueGuard(values []string, shellName string) (string, error) {
	if shellName != "powershell" && shellName != "pwsh" {
		return "", nil
	}
	for _, value := range values {
		if value != "" {
			continue
		}
		const message = "empty environment values require PowerShell 7.5 or newer"
		if version := os.Getenv("_BWENV_PS_VERSION"); version != "" {
			parts := strings.Split(version, ".")
			if len(parts) < 2 {
				return "", fmt.Errorf("invalid PowerShell version")
			}
			major, err := strconv.Atoi(parts[0])
			minor, minorErr := strconv.Atoi(parts[1])
			if err != nil || minorErr != nil {
				return "", fmt.Errorf("invalid PowerShell version")
			}
			if major < 7 || (major == 7 && minor < 5) {
				return "", fmt.Errorf("%s", message)
			}
			return "", nil
		}
		return "if ($PSVersionTable.PSVersion -lt [version]'7.5') { throw '" + message + "' }\n", nil
	}
	return "", nil
}

func decodeState(encoded string) (environmentState, error) {
	var state environmentState
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err == nil {
		err = json.Unmarshal(data, &state)
	}
	if err != nil || state.Values == nil || state.Root == "" {
		return state, fmt.Errorf("invalid bwenv environment state; start a fresh shell")
	}
	seen := map[string]bool{}
	for name := range state.Values {
		if !validName(name) || (state.Values[name] != nil && strings.ContainsRune(*state.Values[name], 0)) {
			return state, fmt.Errorf("invalid variable name or value in bwenv environment state")
		}
		canonical := environmentKey(name)
		if seen[canonical] {
			return state, fmt.Errorf("duplicate variable in bwenv environment state")
		}
		seen[canonical] = true
	}
	return state, nil
}

func rememberState(secrets []provider.Secret) (string, error) {
	root, err := os.Getwd()
	if err != nil {
		return "", err
	}
	state := environmentState{Root: root, Values: map[string]*string{}}
	if encoded, ok := os.LookupEnv(stateVariable); ok {
		state, err = decodeState(encoded)
		if err != nil {
			return "", err
		}
		if state.Root != root {
			return "", fmt.Errorf("deactivate the previous bwenv project first")
		}
	}
	for _, secret := range secrets {
		name := environmentKey(secret.Key)
		if !validName(name) || (state.Values[name] != nil && strings.ContainsRune(*state.Values[name], 0)) {
			return "", fmt.Errorf("reserved environment variable %q", name)
		}
		if _, saved := state.Values[name]; !saved {
			state.Values[name] = nil
			if value, exists := os.LookupEnv(name); exists {
				state.Values[name] = &value
			}
		}
	}
	data, err := json.Marshal(state)
	return base64.StdEncoding.EncodeToString(data), err
}

func environmentKey(key string) string {
	name := shell.SanitizeKey(key)
	if runtime.GOOS == "windows" {
		name = strings.ToUpper(name)
	}
	return name
}

func restoreState(encoded, shellName string) ([]string, error) {
	state, err := decodeState(encoded)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(state.Values))
	for name := range state.Values {
		names = append(names, name)
	}
	sort.Strings(names)
	values := make([]string, 0, len(names))
	for _, value := range state.Values {
		if value != nil {
			values = append(values, *value)
		}
	}
	guard, err := powerShellValueGuard(values, shellName)
	if err != nil {
		return nil, err
	}
	fmt.Print(guard)
	for _, name := range names {
		if value := state.Values[name]; value != nil {
			fmt.Print(assignment(name, *value, shellName))
		} else {
			fmt.Print(unassignment(name, shellName))
		}
	}
	fmt.Print(unassignment(stateVariable, shellName))
	fmt.Print(unassignment(manifestVariable, shellName))
	return names, nil
}

func sortedStateNames(state environmentState) []string {
	names := make([]string, 0, len(state.Values))
	for name := range state.Values {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
