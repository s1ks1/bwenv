#!/usr/bin/env python3
"""Exercise versioned go install via a temporary local module proxy, without a tag."""
import json
import os
from pathlib import Path
import re
import subprocess
import tempfile
import zipfile

MODULE = "github.com/s1ks1/bwenv/v3"
VERSION = "v3.1.0"
ROOT = Path(__file__).resolve().parent.parent


def check():
    original_cache = Path(subprocess.check_output(["go", "env", "GOMODCACHE"], text=True).strip())
    with tempfile.TemporaryDirectory(prefix="bwenv-go-install-") as temporary:
        temp = Path(temporary)
        proxy = temp / "proxy"
        versions = proxy / MODULE / "@v"
        versions.mkdir(parents=True)
        (versions / f"{VERSION}.mod").write_bytes((ROOT / "go.mod").read_bytes())
        (versions / f"{VERSION}.info").write_text(json.dumps({"Version": VERSION, "Time": "2026-01-01T00:00:00Z"}))
        (versions / "list").write_text(VERSION + "\n")
        with zipfile.ZipFile(versions / f"{VERSION}.zip", "w", zipfile.ZIP_DEFLATED) as archive:
            for path in ROOT.rglob("*"):
                relative = path.relative_to(ROOT)
                if any(part.startswith(".") or part in ("dist", "vendor") for part in relative.parts):
                    continue
                if path.is_file() and (path.suffix == ".go" or relative.as_posix() in ("go.mod", "go.sum", "LICENSE")):
                    archive.write(path, f"{MODULE}@{VERSION}/{relative.as_posix()}")
        environment = dict(os.environ, GOMODCACHE=str(temp / "modules"), GOBIN=str(temp / "bin"),
                           GOPROXY=",".join((proxy.as_uri(), (original_cache / "cache/download").as_uri(), "https://proxy.golang.org")),
                           GONOSUMDB=MODULE, GOWORK="off", GOFLAGS="", GOTOOLCHAIN="local")
        binary = temp / "bin" / ("bwenv.exe" if os.name == "nt" else "bwenv")
        for entry in (MODULE, MODULE + "/cmd/bwenv"):
            subprocess.run(["go", "install", entry + "@" + VERSION], cwd=temp, env=environment, check=True)
            output = subprocess.check_output([str(binary), "--version"], env=environment, text=True)
            if not re.search(r"\bv?3\.1\.0\b", output) or "dev" in output or "dirty" in output:
                raise ValueError(f"incorrect module version from {entry}: {output.strip()}")
            subprocess.run([str(binary), "help"], env=environment, check=True, stdout=subprocess.DEVNULL)
            print(f"Verified go install {entry}@{VERSION}")


if __name__ == "__main__":
    check()
