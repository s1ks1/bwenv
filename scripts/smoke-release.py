#!/usr/bin/env python3
"""Run a verified native release binary without a vault or user configuration."""
import argparse
import json
import os
from pathlib import Path
import platform
import runpy
import shutil
import subprocess
import sys
import tarfile
import tempfile
import zipfile


def native_archive(root):
    system = {"Linux": "linux", "Darwin": "darwin", "Windows": "windows"}.get(platform.system())
    arch = {"x86_64": "amd64", "amd64": "amd64", "arm64": "arm64", "aarch64": "arm64"}.get(platform.machine().lower())
    if not system or not arch:
        raise ValueError("unsupported smoke-test platform")
    suffix = f"-{system}-{arch}" + (".zip" if system == "windows" else ".tar.gz")
    matches = list(root.glob(f"bwenv-*{suffix}"))
    if len(matches) != 1:
        raise ValueError(f"missing or ambiguous native archive: {suffix}")
    return matches[0], matches[0].name[len("bwenv-"):-len(suffix)]


def unpack_binary(archive, destination):
    # The release verifier has already enforced the exact regular-file allowlist.
    # Read only the named binary rather than trusting extraction paths or links.
    if archive.suffix == ".zip":
        binary = destination / "bwenv.exe"
        with zipfile.ZipFile(archive) as package:
            binary.write_bytes(package.read("bwenv.exe"))
    else:
        binary = destination / "bwenv"
        with tarfile.open(archive) as package:
            member = package.getmember("bwenv")
            if not member.mode & 0o111:
                raise ValueError("packaged binary is not executable")
            binary.write_bytes(package.extractfile(member).read())
        binary.chmod(0o755)
    return binary


def smoke_powershell(binary, project, env):
    runtimes = [shutil.which(name) for name in ("powershell.exe", "pwsh")]
    if platform.system() == "Windows" and not all(runtimes):
        raise ValueError("Windows package checks require Windows PowerShell 5.1 and PowerShell 7")
    for runtime in filter(None, runtimes):
        script = project / "powershell package smoke.ps1"
        script.write_text(r"""
$ErrorActionPreference = 'Stop'
$global:PSNativeCommandUseErrorActionPreference = $true
$originalEncoding = [Console]::OutputEncoding
function global:prompt { 'package> ' }
function Assert($ok, $message) { if (-not $ok) { throw $message } }
& bwenv hook powershell | Out-String | Invoke-Expression
Assert ($LASTEXITCODE -eq 0) 'packaged hook failed'
$help = bwenv export --help | Out-String
Assert ($help.StartsWith('Usage: bwenv export')) 'wrapper evaluated help'
$global:LASTEXITCODE = 37
Assert ((prompt) -ceq 'package> ') 'custom prompt was replaced'
Assert ($LASTEXITCODE -eq 37) 'prompt changed native exit status'
$env:BW_SESSION = 'package-smoke-session'
$env:OP_SESSION_smoke = 'package-smoke-session'
bwenv lock
Assert ($LASTEXITCODE -eq 0 -and $env:_BWENV_LOCKED -eq '1') 'packaged lock failed'
Assert (-not (Test-Path Env:BW_SESSION) -and -not (Test-Path Env:OP_SESSION_smoke)) 'lock left credentials'
Assert ([Console]::OutputEncoding.CodePage -eq $originalEncoding.CodePage) 'console encoding changed'
Assert ($ErrorActionPreference -eq 'Stop' -and $PSNativeCommandUseErrorActionPreference) 'error preferences changed'
Assert (-not $env:_BWENV_SHELL -and -not $env:_BWENV_PROFILE -and -not $env:_BWENV_PS_VERSION) 'native context leaked'
'Passed packaged PowerShell hook: ' + $PSVersionTable.PSVersion
""", encoding="utf-8-sig")
        shell_env = dict(env, PATH=str(binary.parent))
        result = subprocess.run([runtime, "-NoLogo", "-NoProfile", "-NonInteractive",
                                 "-ExecutionPolicy", "Bypass", "-File", str(script)],
                                cwd=project, env=shell_env, stdin=subprocess.DEVNULL,
                                capture_output=True, encoding="utf-8", errors="replace", timeout=30)
        if result.returncode:
            raise ValueError(f"{runtime}: {result.stdout}{result.stderr}")
        print(result.stdout.strip())


def smoke(binary, version, root):
    home = root / "isolated home"
    project = root / "empty project"
    home.mkdir()
    project.mkdir()
    config_dir = home / ".config" / "bwenv"
    config_dir.mkdir(parents=True)
    env = {key: value for key, value in os.environ.items()
           if not key.upper().startswith(("BW_", "OP_", "_BWENV_", "DIRENV_"))}
    env.update(HOME=str(home), USERPROFILE=str(home), XDG_CONFIG_HOME=str(home / ".config"),
               PATH="", NO_COLOR="1", TERM="dumb")

    def run(args, code=0, contains=()):
        result = subprocess.run([str(binary), *args], cwd=project, env=env,
                                stdin=subprocess.DEVNULL, capture_output=True,
                                encoding="utf-8", errors="strict", timeout=15)
        output = result.stdout + result.stderr
        if result.returncode != code:
            raise ValueError(f"{args}: exit {result.returncode}, expected {code}: {output}")
        for text in contains:
            if text not in output:
                raise ValueError(f"{args}: missing {text!r}: {output}")
        return output

    if run(["--version"]).strip() != f"bwenv {version}":
        raise ValueError("binary version does not match its archive")
    commands = ("init", "login", "list", "refresh", "status", "lock", "doctor")
    run(["help"], contains=(*commands, "Daily workflow"))
    run(["help", "--all"], contains=("export", "config"))
    run([], contains=commands)
    if run(["root"]).strip():
        raise ValueError("root lookup outside a project should be silent")
    run(["status"], contains=("bwenv init",))
    run(["list"], code=1, contains=("bwenv init",))
    run(["doctor"], code=1, contains=("bwenv init",))
    run(["invalid-smoke-command"], code=1, contains=("unknown command",))

    for theme in ("nordic", "hacker", "bauhaus", "simple", "swiss", "dracula"):
        for detail in ("quiet", "normal", "detailed"):
            for icons in ("unicode", "emoji", "nerd", "none"):
                (config_dir / "config.json").write_text(json.dumps({
                    "theme": theme, "output_detail": detail, "icon_style": icons,
                    "show_emoji": True,
                }), encoding="utf-8")
                output = run(["help"], contains=commands)
                if ("Daily workflow" in output) != (detail == "detailed"):
                    raise ValueError(f"incorrect help detail: {theme}/{detail}/{icons}")
                if detail == "quiet" and (not output.isascii() or "\x1b" in output):
                    raise ValueError(f"quiet help contains visual noise: {theme}/{icons}")
    print(f"Passed native smoke test: {binary.name} {version}; commands and 72 appearance combinations")
    smoke_powershell(binary, project, env)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("dist", type=Path)
    parser.add_argument("--binary", type=Path, help="test an installed binary against the verified native archive version")
    args = parser.parse_args()
    root = args.dist.resolve()
    runpy.run_path(str(Path(__file__).with_name("verify-release.py")))["verify"](root)
    archive, version = native_archive(root)
    with tempfile.TemporaryDirectory(prefix="bwenv package smoke ") as temporary:
        workspace = Path(temporary)
        binary = args.binary.resolve() if args.binary else unpack_binary(archive, workspace)
        smoke(binary, version, workspace)


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, KeyError, subprocess.SubprocessError, tarfile.TarError, zipfile.BadZipFile) as error:
        print(f"Package smoke test failed: {error}", file=sys.stderr)
        sys.exit(1)
