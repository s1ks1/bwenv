#!/usr/bin/env python3
"""Generate package-manager manifests from verified release assets, or publish one."""
import argparse
import base64
import importlib.util
import json
from pathlib import Path
import re
import subprocess

REPOSITORY = "s1ks1/bwenv"
CHANNELS = {
    "homebrew": ("s1ks1/homebrew-bwenv", "Casks/bwenv.rb", "bwenv.rb"),
    "scoop": ("s1ks1/scoop-bwenv", "bwenv.json", "bwenv.json"),
}
DESCRIPTION = "Sync secrets from Bitwarden or 1Password into your shell"


def stable_version(tag):
    if not re.fullmatch(r"v3\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)", tag):
        raise ValueError("expected a stable v3 release tag")
    return tag[1:]


def generate(root, tag, output):
    version = stable_version(tag)
    spec = importlib.util.spec_from_file_location("verify_release", Path(__file__).with_name("verify-release.py"))
    verifier = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(verifier)
    verifier.verify(root)
    checksums = dict((line.split()[1], line.split()[0]) for line in (root / "checksums.txt").read_text().splitlines())
    base = f"https://github.com/{REPOSITORY}/releases/download/{tag}"

    def asset(target, extension):
        name = f"bwenv-{version}-{target}.{extension}"
        if name not in checksums:
            raise ValueError("assets do not match the requested release tag")
        return f"{base}/{name}", checksums[name]

    arm_url, arm_hash = asset("darwin-arm64", "tar.gz")
    intel_url, intel_hash = asset("darwin-amd64", "tar.gz")
    windows_url, windows_hash = asset("windows-amd64", "zip")
    cask = f'''# Generated from verified release assets. DO NOT EDIT.
cask "bwenv" do
  version "{version}"
  on_arm do
    sha256 "{arm_hash}"
    url "{arm_url}"
  end
  on_intel do
    sha256 "{intel_hash}"
    url "{intel_url}"
  end
  name "bwenv"
  desc "{DESCRIPTION}"
  homepage "https://github.com/{REPOSITORY}"
  binary "bwenv"
  caveats <<~EOS
    Install Bitwarden CLI (bw) or 1Password CLI (op), then run bwenv init.
    Follow the shell setup steps printed by init. Run bwenv status to check setup.
  EOS
end
'''
    scoop = {
        "version": version,
        "architecture": {"64bit": {"url": windows_url, "hash": windows_hash, "bin": "bwenv.exe"}},
        "homepage": f"https://github.com/{REPOSITORY}",
        "license": "MIT",
        "description": DESCRIPTION,
        "post_install": ["Write-Host 'Run ''bwenv status'' to verify your setup.' -ForegroundColor Green"],
    }
    output.mkdir(parents=True, exist_ok=True)
    (output / "bwenv.rb").write_text(cask)
    (output / "bwenv.json").write_text(json.dumps(scoop, indent=2) + "\n")


def api(endpoint, payload=None):
    command = ["gh", "api", endpoint]
    if payload is not None:
        command += ["--method", "PUT", "--input", "-"]
    result = subprocess.run(command, input=json.dumps(payload) if payload else None,
                            text=True, check=True, capture_output=True)
    return json.loads(result.stdout)


def publish(channel, directory, tag):
    version = stable_version(tag)
    repository, path, filename = CHANNELS[channel]
    content = (directory / filename).read_bytes()
    # Refuse a stale manual retry after a newer version has become latest.
    latest = api(f"repos/{REPOSITORY}/releases/latest")
    if latest["tag_name"] != tag or latest["draft"] or latest["prerelease"]:
        raise ValueError("only the latest published stable release can update installation channels")
    endpoint = f"repos/{repository}/contents/{path}"
    current = api(endpoint + "?ref=main")
    previous = base64.b64decode(current["content"])
    if previous == content:
        print(f"{channel} already points to {tag}")
        return
    match = re.search(rb'"version"\s*:\s*"([0-9.]+)"|version\s+"([0-9.]+)"', previous)
    if not match:
        raise ValueError("cannot determine current package version")
    old = next(group.decode() for group in match.groups() if group)
    if tuple(map(int, old.split("."))) > tuple(map(int, version.split("."))):
        raise ValueError("refusing to downgrade an installation channel")
    api(endpoint, {"message": f"chore: release bwenv {tag}", "branch": "main", "sha": current["sha"],
                   "content": base64.b64encode(content).decode()})
    print(f"Updated {channel} to {tag}")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    sub = parser.add_subparsers(dest="command", required=True)
    gen = sub.add_parser("generate")
    gen.add_argument("assets", type=Path)
    gen.add_argument("tag")
    gen.add_argument("output", type=Path)
    pub = sub.add_parser("publish")
    pub.add_argument("channel", choices=CHANNELS)
    pub.add_argument("directory", type=Path)
    pub.add_argument("tag")
    args = parser.parse_args()
    try:
        if args.command == "generate":
            generate(args.assets, args.tag, args.output)
        else:
            publish(args.channel, args.directory, args.tag)
    except (OSError, ValueError, KeyError, subprocess.CalledProcessError) as error:
        parser.exit(1, f"Package channel update failed: {error}\n")
