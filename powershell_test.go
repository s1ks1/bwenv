package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/s1ks1/bwenv/v3/internal/project"
)

// Exercise the actual parent-shell environment, not just generated script text.
// Windows CI runs this lifecycle in both Windows PowerShell and PowerShell 7.
func TestPowerShellIntegration(t *testing.T) {
	var shells []string
	for _, name := range []string{"pwsh", "powershell.exe"} {
		if path, err := exec.LookPath(name); err == nil {
			shells = append(shells, path)
		} else if runtime.GOOS == "windows" {
			t.Fatalf("Windows integration requires %s: %v", name, err)
		}
	}
	if len(shells) == 0 {
		t.Skip("PowerShell not installed")
	}
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	bin, base := t.TempDir(), t.TempDir()
	suffix := ""
	if runtime.GOOS == "windows" {
		suffix = ".exe"
	}
	for target, source := range map[string]string{"bwenv": "./cmd/bwenv", "bw": "./tests/fixtures/fakecli", "op": "./tests/fixtures/fakecli"} {
		if out, err := exec.Command("go", "build", "-o", filepath.Join(bin, target+suffix), source).CombinedOutput(); err != nil {
			t.Fatalf("build %s: %v\n%s", target, err, out)
		}
	}
	first, second := filepath.Join(base, "first projekat žć"), filepath.Join(base, "second")
	for dir, item := range map[string]string{first: "item-1", second: "item-2"} {
		if err := os.MkdirAll(filepath.Join(dir, "nested"), 0755); err != nil {
			t.Fatal(err)
		}
		cfg := project.Config{Version: 1, Provider: "bitwarden", Project: project.Metadata{FolderName: "Fixture", FolderID: "folder-1", Items: []string{item}}, Activation: project.Activation{Mode: "shell"}}
		if err := project.Write(filepath.Join(dir, ".bwenv.toml"), cfg); err != nil {
			t.Fatal(err)
		}
		if err := project.SetApproval(dir, true); err != nil {
			t.Fatal(err)
		}
	}
	third := filepath.Join(base, "onepassword")
	if err := os.MkdirAll(third, 0755); err != nil {
		t.Fatal(err)
	}
	cfg := project.Config{Version: 1, Provider: "1password", Project: project.Metadata{FolderName: "Fixture", FolderID: "vault-1", Items: []string{"item-1"}}, Activation: project.Activation{Mode: "shell"}}
	if err := project.Write(filepath.Join(third, ".bwenv.toml"), cfg); err != nil {
		t.Fatal(err)
	}
	if err := project.SetApproval(third, true); err != nil {
		t.Fatal(err)
	}
	for _, path := range shells {
		t.Run(filepath.Base(path), func(t *testing.T) {
			// Each runtime gets its own checkout because remove deletes config.
			firstConfig, err := os.ReadFile(filepath.Join(first, ".bwenv.toml"))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.WriteFile(filepath.Join(first, ".bwenv.toml"), firstConfig, 0600) })
			if err := project.SetApproval(first, true); err != nil {
				t.Fatal(err)
			}
			log := filepath.Join(t.TempDir(), "calls.log")
			script := `
$ErrorActionPreference = 'Stop'
$global:PSNativeCommandUseErrorActionPreference = $true
$originalEncoding = [Console]::OutputEncoding
function global:prompt { 'custom> ' }
function Assert($ok, $message) { if (-not $ok) { throw $message } }
& bwenv hook powershell | Out-String | Invoke-Expression
Set-Location -LiteralPath (Join-Path $env:TEST_FIRST 'nested')
_bwenv_prompt_hook
Assert ($env:API_KEY -ceq 'fake-secret-value') 'initial activation'
Assert (-not $env:DB_URL) 'unexpected second project variable'
Set-Location -LiteralPath $env:TEST_FIRST
& (Get-Command bwenv -CommandType Application | Select-Object -First 1).Source hook powershell | Out-String | Invoke-Expression
$global:LASTEXITCODE = 37
Assert ((prompt) -ceq 'custom> ') 'custom prompt was replaced'
Assert ($LASTEXITCODE -eq 37) 'prompt changed native exit status'
Assert ((bwenv list) -ceq 'API_KEY') 'list through wrapper'
foreach ($command in @('export','lock','login','refresh','deactivate')) {
    $help = bwenv $command --help | Out-String
    Assert ($help.StartsWith('Usage: bwenv ' + $command)) ('help evaluated: ' + $command)
}
Assert ($env:API_KEY -ceq 'fake-secret-value') 'help mutated environment'
Assert ([Console]::OutputEncoding.CodePage -eq $originalEncoding.CodePage) 'console encoding not restored'
Assert ($ErrorActionPreference -eq 'Stop' -and $PSNativeCommandUseErrorActionPreference) 'caller error preferences changed'
Assert (-not $env:_BWENV_SHELL -and -not $env:_BWENV_PROFILE -and -not $env:_BWENV_PS_VERSION) 'native context leaked'
Set-Location -LiteralPath $env:TEST_SECOND
_bwenv_prompt_hook
Assert ($env:API_KEY -ceq $env:ORIGINAL) 'project switch did not restore original'
Assert ($env:DB_URL -ceq 'fake-database-value') 'second activation'
Set-Location -LiteralPath $env:TEST_BASE
_bwenv_prompt_hook
Assert ($env:API_KEY -ceq $env:ORIGINAL) 'leaving project did not restore original'
Assert (-not $env:DB_URL -and -not $env:_BWENV_STATE) 'state not cleared'
Set-Location -LiteralPath $env:TEST_FIRST
$env:BWENV_FAKE_SCENARIO = 'expired'
_bwenv_prompt_hook
_bwenv_prompt_hook
_bwenv_prompt_hook
Assert ($env:API_KEY -ceq $env:ORIGINAL) 'failed activation mutated environment'
$env:BWENV_FAKE_SCENARIO = $null
$env:BW_SESSION = 'renewed-session'
_bwenv_prompt_hook
Assert ($env:API_KEY -ceq 'fake-secret-value') 'session change did not retry'
bwenv refresh
Assert ($LASTEXITCODE -eq 0 -and $env:API_KEY -ceq 'fake-secret-value') 'refresh'
bwenv export --project .
Assert ($LASTEXITCODE -eq 0 -and $env:API_KEY -ceq 'fake-secret-value') 'export'
bwenv disallow
Assert ($LASTEXITCODE -eq 0 -and $env:API_KEY -ceq $env:ORIGINAL) 'disallow did not restore'
bwenv allow
Assert ($LASTEXITCODE -eq 0 -and $env:API_KEY -ceq 'fake-secret-value') 'allow did not load'
$env:BWENV_FAKE_SCENARIO = 'lock-error'
bwenv logout
Assert ($LASTEXITCODE -ne 0) 'logout failure not reported'
Assert (-not $env:BW_SESSION -and -not $env:_BWENV_STATE) 'failed logout did not clean shell'
Assert ($env:API_KEY -ceq $env:ORIGINAL) 'lock did not restore original'
$env:BWENV_FAKE_SCENARIO = $null
_bwenv_prompt_hook
Assert ($env:API_KEY -ceq $env:ORIGINAL) 'lock auto-reactivated'
$env:BW_SESSION = 'valid-session'
bwenv login
Assert ($LASTEXITCODE -eq 0 -and $env:API_KEY -ceq 'fake-secret-value' -and -not $env:_BWENV_LOCKED) 'login did not resume'
$raw = bwenv export --project . --shell bash | Out-String
Assert ($LASTEXITCODE -eq 0 -and $raw.Contains('export API_KEY=')) 'explicit Bash output was evaluated'
$beforeLock = @(Get-Content -LiteralPath $env:BWENV_FAKE_LOG).Count
$env:OP_SESSION_fixture = 'fake-op-session'
bwenv lock
Assert ($LASTEXITCODE -eq 0 -and $env:API_KEY -ceq $env:ORIGINAL) 'local lock did not restore'
Assert (-not $env:BW_SESSION -and -not $env:OP_SESSION_fixture) 'local lock left credentials'
Assert (@(Get-Content -LiteralPath $env:BWENV_FAKE_LOG).Count -eq $beforeLock) 'local lock called provider'
$env:BW_SESSION = 'valid-session'
bwenv login
bwenv remove
Assert ($LASTEXITCODE -eq 0 -and $env:API_KEY -ceq $env:ORIGINAL) 'remove did not restore'
Assert (-not (Test-Path -LiteralPath (Join-Path $env:TEST_FIRST '.bwenv.toml'))) 'remove left project config'
$env:BWENV_FAKE_SCENARIO = 'service-account'
$env:OP_SERVICE_ACCOUNT_TOKEN = 'fake-service-token'
Set-Location -LiteralPath $env:TEST_THIRD
bwenv login
Assert ($LASTEXITCODE -eq 0 -and $env:API_KEY -ceq 'fake-secret-value') '1Password login with vault scope'
bwenv logout
Assert ($LASTEXITCODE -eq 0 -and -not $env:OP_SERVICE_ACCOUNT_TOKEN) '1Password service-account cleanup'
Assert ($env:API_KEY -ceq $env:ORIGINAL) '1Password did not restore original'
'lifecycle-ok'
`
			file := filepath.Join(t.TempDir(), "lifecycle.ps1")
			if err := os.WriteFile(file, []byte("\xef\xbb\xbf"+script), 0600); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			defer cancel()
			cmd := exec.CommandContext(ctx, path, "-NoLogo", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-File", file)
			original := "original ' \" ` $([IO.File]::WriteAllText('forbidden','bad'))\nsecond line žć"
			cmd.Env = append(os.Environ(), "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"), "BW_SESSION=fixture-session", "XDG_CONFIG_HOME="+t.TempDir(), "BWENV_FAKE_LOG="+log, "API_KEY="+original, "ORIGINAL="+original, "TEST_FIRST="+first, "TEST_SECOND="+second, "TEST_THIRD="+third, "TEST_BASE="+base)
			out, err := cmd.CombinedOutput()
			if err != nil || !strings.Contains(string(out), "lifecycle-ok") {
				t.Fatalf("PowerShell lifecycle: %v\n%s", err, out)
			}
			calls, err := os.ReadFile(log)
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Count(string(calls), "list items"); got != 10 {
				t.Fatalf("fetches = %d, want 10 (no repeated prompt/reload fetch):\n%s\n%s", got, calls, out)
			}
			if _, err := os.Stat(filepath.Join(first, "forbidden")); !os.IsNotExist(err) {
				t.Fatal("environment value was executed")
			}
		})
	}
}
