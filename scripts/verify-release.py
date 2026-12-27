#!/usr/bin/env python3
"""Verify an unpublished GoReleaser dist directory without executing artifacts."""
import hashlib
import json
from pathlib import Path
import re
import stat
import sys
import tarfile
import zipfile

TARGETS = ("linux-amd64", "linux-arm64", "darwin-amd64", "darwin-arm64", "windows-amd64")


def verify(root):
    root = Path(root)
    manifest = root / "checksums.txt"
    if manifest.is_symlink() or not manifest.is_file():
        raise ValueError("checksum manifest must be a regular file")
    checked = set()
    for line in manifest.read_text().splitlines():
        match = re.fullmatch(r"([a-fA-F0-9]{64})[ \t]+\*?([A-Za-z0-9][A-Za-z0-9_.+-]*)", line)
        if not match:
            raise ValueError("invalid checksum entry")
        digest, name = match.groups()
        if name in checked:
            raise ValueError("duplicate checksum path")
        path = root / name
        if path.is_symlink() or not path.is_file():
            raise ValueError(f"artifact must be a regular file: {name}")
        if hashlib.sha256(path.read_bytes()).hexdigest() != digest.lower():
            raise ValueError(f"checksum mismatch: {name}")
        checked.add(name)

    expected = set()
    versions = set()
    for target in TARGETS:
        extension = ".zip" if target.startswith("windows") else ".tar.gz"
        candidates = list(root.glob(f"bwenv-*-{target}{extension}"))
        if len(candidates) != 1:
            raise ValueError(f"missing or ambiguous archive for {target}")
        archive = candidates[0]
        version = archive.name[len("bwenv-"):-len(f"-{target}{extension}")]
        if not re.fullmatch(r"\d+\.\d+\.\d+(?:-[A-Za-z0-9.-]+)?", version):
            raise ValueError(f"invalid archive version: {archive.name}")
        versions.add(version)
        if archive.name not in checked:
            raise ValueError("archive not covered by checksums")
        if extension == ".zip":
            with zipfile.ZipFile(archive) as file:
                members = file.infolist()
                names = [member.filename for member in members]
                regular = all(not member.is_dir() and
                              stat.S_IFMT(member.external_attr >> 16) in (0, stat.S_IFREG)
                              and member.file_size > 0 for member in members)
                if file.testzip() is not None:
                    raise ValueError(f"corrupt archive: {archive.name}")
            binary = "bwenv.exe"
        else:
            with tarfile.open(archive) as file:
                members = file.getmembers()
                names = [member.name for member in members]
                regular = all(member.isfile() and member.size > 0 for member in members)
            binary = "bwenv"
        if not regular or len(names) != 4 or set(names) != {binary, "LICENSE", "README.md", "THIRD_PARTY_NOTICES.txt"}:
            raise ValueError(f"archive must contain only the binary, LICENSE, README.md and THIRD_PARTY_NOTICES.txt: {archive.name}")
        sbom = root / (archive.name + ".sbom.json")
        if sbom.name not in checked:
            raise ValueError("SBOM not covered by checksums")
        data = json.loads(sbom.read_text())
        if not isinstance(data, dict) or data.get("bomFormat") != "CycloneDX" or not isinstance(data.get("components"), list) or not data["components"]:
            raise ValueError(f"missing dependency inventory: {sbom.name}")
        expected.update((archive.name, sbom.name))
    if len(versions) != 1:
        raise ValueError("platform archive versions differ")
    version = versions.pop()
    for arch in ("amd64", "arm64"):
        for extension in ("deb", "rpm"):
            name = f"bwenv_{version}_{arch}.{extension}"
            if name not in checked or (root / name).stat().st_size == 0:
                raise ValueError(f"missing checksummed package: {name}")
            expected.add(name)
    if checked != expected:
        raise ValueError("checksum manifest contains unexpected artifacts")
    for pattern in ("*.tar.gz", "*.zip", "*.deb", "*.rpm", "*.sbom.json"):
        if any(path.name not in expected for path in root.glob(pattern)):
            raise ValueError("unexpected distribution file")
    print(f"Verified five platform archives, five SBOMs and four Linux packages ({len(checked)} checksums)")


if __name__ == "__main__":
    try:
        verify(sys.argv[1])
    except (OSError, ValueError, KeyError, IndexError, tarfile.TarError, zipfile.BadZipFile) as error:
        print(f"Release verification failed: {error}", file=sys.stderr)
        sys.exit(1)
