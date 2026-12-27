"""Release gate regression fixtures; no downloaded artifacts are executed."""
import contextlib
import hashlib
import importlib.util
import io
import json
from pathlib import Path
import stat
import tarfile
import tempfile
import unittest
import warnings
import zipfile

spec = importlib.util.spec_from_file_location("verify_release", Path(__file__).with_name("verify-release.py"))
release = importlib.util.module_from_spec(spec)
spec.loader.exec_module(release)


class ReleaseVerificationTest(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name)
        for target in release.TARGETS:
            ext = ".zip" if target.startswith("windows") else ".tar.gz"
            path = self.root / f"bwenv-3.1.0-dev-{target}{ext}"
            self.archive(path)
            Path(str(path) + ".sbom.json").write_text(json.dumps({"bomFormat": "CycloneDX", "components": [{"name": "bwenv"}]}))
        for arch in ("amd64", "arm64"):
            for ext in ("deb", "rpm"):
                (self.root / f"bwenv_3.1.0-dev_{arch}.{ext}").write_bytes(b"package fixture")
        self.checksums()

    def archive(self, path, extra=None, kind=None):
        names = ["bwenv.exe" if path.suffix == ".zip" else "bwenv", "LICENSE", "README.md", "THIRD_PARTY_NOTICES.txt"]
        if extra and (extra not in names or kind is None):
            names.append(extra)
        if path.suffix == ".zip":
            with warnings.catch_warnings():
                warnings.simplefilter("ignore", UserWarning)
                with zipfile.ZipFile(path, "w") as file:
                    for name in names:
                        entry = zipfile.ZipInfo(name)
                        entry.external_attr = ((stat.S_IFLNK if kind == "link" and name == extra else stat.S_IFREG) | 0o644) << 16
                        file.writestr(entry, b"fixture")
        else:
            with tarfile.open(path, "w:gz") as file:
                for name in names:
                    entry = tarfile.TarInfo(name)
                    entry.size = 7
                    if name == extra and kind:
                        entry.type = tarfile.SYMTYPE if kind == "link" else tarfile.FIFOTYPE
                        entry.linkname = "bwenv"
                        entry.size = 0
                    file.addfile(entry, io.BytesIO(b"fixture"))

    def checksums(self):
        entries = [f"{hashlib.sha256(path.read_bytes()).hexdigest()}  {path.name}\n" for path in sorted(self.root.iterdir()) if path.name != "checksums.txt"]
        (self.root / "checksums.txt").write_text("".join(entries))

    def verify(self):
        with contextlib.redirect_stdout(io.StringIO()):
            release.verify(self.root)

    def test_complete_release(self):
        self.verify()

    def test_extra_duplicate_and_special_archive_entries(self):
        for target, ext, extra, kind in (
            ("linux-amd64", ".tar.gz", ".env", None),
            ("linux-amd64", ".tar.gz", "README.md", None),
            ("linux-amd64", ".tar.gz", "bwenv", "link"),
            ("linux-amd64", ".tar.gz", "bwenv", "fifo"),
            ("windows-amd64", ".zip", "bwenv.exe", "link"),
            ("windows-amd64", ".zip", "../bwenv.exe", None),
        ):
            with self.subTest(extra=extra, kind=kind, target=target):
                path = self.root / f"bwenv-3.1.0-dev-{target}{ext}"
                self.archive(path, extra, kind)
                self.checksums()
                with self.assertRaises(ValueError):
                    self.verify()
                self.archive(path)

    def test_invalid_checksum_entries(self):
        manifest = self.root / "checksums.txt"
        valid = manifest.read_text()
        for line in (valid.splitlines()[0], "0" * 64 + "  ../outside", "0" * 64 + "  dir\\file", "not-a-digest  README.md"):
            with self.subTest(line=line):
                manifest.write_text(valid + line + "\n")
                with self.assertRaises(ValueError):
                    self.verify()

    def test_extra_distribution_file(self):
        (self.root / "debug.zip").write_bytes(b"unpublished")
        with self.assertRaises(ValueError):
            self.verify()
        self.checksums()
        with self.assertRaises(ValueError):
            self.verify()

    def test_changed_artifact(self):
        (self.root / "bwenv_3.1.0-dev_amd64.deb").write_bytes(b"changed")
        with self.assertRaisesRegex(ValueError, "checksum mismatch"):
            self.verify()

    def test_missing_inventory(self):
        next(self.root.glob("*.sbom.json")).write_text('{}')
        self.checksums()
        with self.assertRaisesRegex(ValueError, "dependency inventory"):
            self.verify()

    def test_version_mismatch(self):
        path = self.root / "bwenv-3.1.0-dev-linux-amd64.tar.gz"
        path.rename(self.root / path.name.replace("3.1.0-dev", "3.2.0"))
        Path(str(path) + ".sbom.json").rename(self.root / (path.name.replace("3.1.0-dev", "3.2.0") + ".sbom.json"))
        self.checksums()
        with self.assertRaisesRegex(ValueError, "versions differ"):
            self.verify()

    def test_artifact_symlink(self):
        path = self.root / "bwenv_3.1.0-dev_amd64.deb"
        path.unlink()
        path.symlink_to("bwenv_3.1.0-dev_arm64.deb")
        with self.assertRaisesRegex(ValueError, "regular file"):
            self.verify()


if __name__ == "__main__":
    unittest.main()
