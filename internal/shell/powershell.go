package shell

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func installPowerShellWrapper(path, display string) (bool, string, error) {
	data, err := ReadRCText(path)
	if err != nil && !os.IsNotExist(err) {
		return false, display, err
	}
	if strings.Contains(string(data), strings.TrimSpace(PowerShellWrapper)) {
		return false, display, nil
	}
	if strings.Contains(string(data), wrapperMarker) {
		return false, display, fmt.Errorf("unrecognized PowerShell wrapper in %s; preserve custom code and reinstall the bwenv hook", display)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return false, display, err
	}
	err = WriteRCText(path, append(data, []byte(PowerShellWrapper)...))
	return err == nil, display, err
}

// PowerShellWrapper is shared by profile installation and the manual hook.
// Only native bwenv output is evaluated; help and failed commands are text.
const PowerShellWrapper = `
# bwenv shell wrapper - PowerShell
function global:_bwenv_native {
    param([string[]] $Arguments)
    $oldShell = $env:_BWENV_SHELL
    $oldProfile = $env:_BWENV_PROFILE
    $oldVersion = $env:_BWENV_PS_VERSION
    $oldEncoding = [Console]::OutputEncoding
    # Keep cleanup output available even when a user's native error preference
    # would otherwise throw before the wrapper can restore the environment.
    $PSNativeCommandUseErrorActionPreference = $false
    $ErrorActionPreference = 'Continue'
    try {
        [Console]::OutputEncoding = New-Object System.Text.UTF8Encoding($false)
        $env:_BWENV_SHELL = 'powershell'
        $env:_BWENV_PROFILE = [string] $PROFILE
        $env:_BWENV_PS_VERSION = $PSVersionTable.PSVersion.ToString()
        $binary = (Get-Command bwenv -CommandType Application -ErrorAction Stop | Select-Object -First 1).Source
        & $binary @Arguments
        $global:LASTEXITCODE = $LASTEXITCODE
    } catch {
        $global:LASTEXITCODE = 1
        throw
    } finally {
        [Console]::OutputEncoding = $oldEncoding
        if ($null -eq $oldShell) { Remove-Item Env:_BWENV_SHELL -ErrorAction SilentlyContinue } else { $env:_BWENV_SHELL = $oldShell }
        if ($null -eq $oldProfile) { Remove-Item Env:_BWENV_PROFILE -ErrorAction SilentlyContinue } else { $env:_BWENV_PROFILE = $oldProfile }
        if ($null -eq $oldVersion) { Remove-Item Env:_BWENV_PS_VERSION -ErrorAction SilentlyContinue } else { $env:_BWENV_PS_VERSION = $oldVersion }
    }
}
function global:bwenv {
    if ($args.Count -eq 0 -or $args -contains '--help' -or $args -contains '-h') {
        _bwenv_native -Arguments $args
        return
    }
    $command = [string] $args[0]
    $evaluate = @('allow','disallow','deny','remove','clean','export','load','login','auth','activate','deactivate','refresh','lock','logout') -contains $command
    # Explicit output for another shell is data for the caller, not PS code.
    for ($i = 1; $i -lt $args.Count; $i++) {
        $dialect = $null
        if ($args[$i] -eq '--shell' -and $i + 1 -lt $args.Count) { $dialect = $args[$i + 1] }
        elseif ($args[$i] -match '^--shell=(.+)$') { $dialect = $Matches[1] }
        if ($dialect -and @('powershell','pwsh','auto') -notcontains $dialect) { $evaluate = $false }
    }
    if (-not $evaluate) {
        _bwenv_native -Arguments $args
        return
    }
    $nativeArgs = @($args)
    if (($command -eq 'export' -or $command -eq 'load') -and -not ($args -contains '--shell') -and -not ($args -match '^--shell=')) {
        $nativeArgs += @('--shell','powershell')
    }
    $output = @(_bwenv_native -Arguments $nativeArgs)
    $code = $LASTEXITCODE
    try {
        # Lock cleanup also applies when provider-wide logout fails.
        if (($code -eq 0 -or $command -eq 'lock' -or $command -eq 'logout') -and $output.Count -gt 0) {
            Invoke-Expression ($output -join [Environment]::NewLine) -ErrorAction Stop
        }
    } catch {
        $code = 1
        throw
    } finally {
        $global:LASTEXITCODE = $code
    }
}
# end bwenv shell wrapper - PowerShell
`
