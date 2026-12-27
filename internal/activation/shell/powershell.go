package shell

import runshell "github.com/s1ks1/bwenv/v3/internal/shell"

const hookPowerShell = hookMarker + "\n" + runshell.PowerShellWrapper + `
function global:_bwenv_prompt_hook {
    # bwenv root returns an opaque project/config token, not executable code.
    $rootOutput = @(_bwenv_native -Arguments @('root','--shell-only','--fingerprint') 2>$null)
    if ($LASTEXITCODE -ne 0 -or $rootOutput.Count -gt 1) { return }
    $root = $rootOutput -join ''
    # Ignore help from an older executable accidentally found on PATH.
    if ($root -and -not [IO.Path]::IsPathRooted($root)) { return }
    if ($root -ceq $env:_bwenv_attempted_root -and [string]$env:BW_SESSION -ceq [string]$env:_bwenv_attempted_session) { return }
    $env:_bwenv_attempted_root = $root
    $env:_bwenv_attempted_session = [string] $env:BW_SESSION
    if ($root -cne $env:_bwenv_active_root) {
        if ($env:_bwenv_active_root -and $env:_BWENV_STATE) {
            # bwenv deactivate restores the previous environment first.
            bwenv deactivate --shell powershell --quiet
            if ($LASTEXITCODE -ne 0) { return }
        }
        $env:_bwenv_active_root = $null
        if ($root) {
            # bwenv activate never prompts during automatic loading.
            bwenv activate --shell powershell
            if ($LASTEXITCODE -ne 0) { return }
            $env:_bwenv_active_root = $root
        }
    }
}
# Preserve themed/custom prompts, and avoid wrapping our own prompt on reload.
if (-not (Test-Path variable:global:_bwenv_prompt_installed)) {
    $global:_bwenv_previous_prompt = (Get-Item function:prompt -ErrorAction SilentlyContinue).ScriptBlock
    $global:_bwenv_prompt_installed = $true
}
function global:prompt {
    $previousExitCode = $global:LASTEXITCODE
    try {
        _bwenv_prompt_hook
        if ($env:_BWENV_LOGIN_REQUIRED -and $env:_BWENV_LOGIN_REQUIRED -ne $global:_bwenv_login_notified) {
            $global:_bwenv_login_notified = $env:_BWENV_LOGIN_REQUIRED
            _bwenv_native -Arguments @('login-hint') | Out-Host
        } elseif (-not $env:_BWENV_LOGIN_REQUIRED) {
            $global:_bwenv_login_notified = $null
        }
    } finally {
        $global:LASTEXITCODE = $previousExitCode
    }
    if ($global:_bwenv_previous_prompt) { & $global:_bwenv_previous_prompt }
    else { 'PS ' + $executionContext.SessionState.Path.CurrentLocation + '> ' }
}
# end bwenv native PowerShell hook
`
