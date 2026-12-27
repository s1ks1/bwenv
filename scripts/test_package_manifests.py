"""Package channels must use verified assets and reject stale publication."""
import base64
import contextlib
import hashlib
import importlib.util
import io
import json
from pathlib import Path
import unittest
from unittest.mock import patch

import test_verify_release

spec = importlib.util.spec_from_file_location("package_manifests", Path(__file__).with_name("package-manifests.py"))
packages = importlib.util.module_from_spec(spec)
spec.loader.exec_module(packages)


class PackageManifestsTest(unittest.TestCase):
    def setUp(self):
        fixture = test_verify_release.ReleaseVerificationTest()
        fixture.setUp()
        self.addCleanup(fixture.doCleanups)
        self.root = fixture.root
        for path in list(self.root.iterdir()):
            if "3.1.0-dev" in path.name:
                path.rename(path.with_name(path.name.replace("3.1.0-dev", "3.1.0")))
        fixture.checksums()
        self.output = self.root / "manifests"

    def generate(self, tag="v3.1.0"):
        with contextlib.redirect_stdout(io.StringIO()):
            packages.generate(self.root, tag, self.output)

    def test_correct_urls_hashes_and_architectures(self):
        self.generate()
        manifest = json.loads((self.output / "bwenv.json").read_text())
        windows = manifest["architecture"]["64bit"]
        self.assertEqual(manifest["version"], "3.1.0")
        self.assertEqual(windows["url"], "https://github.com/s1ks1/bwenv/releases/download/v3.1.0/bwenv-3.1.0-windows-amd64.zip")
        self.assertEqual(windows["hash"], hashlib.sha256((self.root / "bwenv-3.1.0-windows-amd64.zip").read_bytes()).hexdigest())
        cask = (self.output / "bwenv.rb").read_text()
        for arch in ("arm64", "amd64"):
            name = f"bwenv-3.1.0-darwin-{arch}.tar.gz"
            self.assertIn(name, cask)
            self.assertIn(hashlib.sha256((self.root / name).read_bytes()).hexdigest(), cask)
        self.assertNotIn("xattr", cask)
        self.assertNotIn("quarantine", cask)

    def test_corruption_blocks_generation(self):
        (self.root / "bwenv-3.1.0-windows-amd64.zip").write_bytes(b"corrupt")
        with self.assertRaisesRegex(ValueError, "checksum mismatch"):
            self.generate()
        self.assertFalse(self.output.exists())

    def test_invalid_or_mismatched_tags_block_generation(self):
        for tag in ("v3.1.0-rc.1", "v2.4.1", "v3.01.0", "v3.2.0", "../v3.1.0"):
            with self.subTest(tag=tag), self.assertRaises(ValueError):
                self.generate(tag)
        self.assertFalse(self.output.exists())

    def test_publish_is_idempotent_and_uses_content_lease(self):
        self.generate()
        content = (self.output / "bwenv.json").read_bytes()
        latest = {"tag_name": "v3.1.0", "draft": False, "prerelease": False}
        for previous in (content, b'{"version":"3.0.2"}'):
            current = {"sha": "expected-sha", "content": base64.b64encode(previous).decode()}
            with patch.object(packages, "api", side_effect=[latest, current, {}]) as api, contextlib.redirect_stdout(io.StringIO()):
                packages.publish("scoop", self.output, "v3.1.0")
                self.assertEqual(api.call_count, 2 if previous == content else 3)
                if previous != content:
                    payload = api.call_args.args[1]
                    self.assertEqual(payload["sha"], "expected-sha")
                    self.assertEqual(base64.b64decode(payload["content"]), content)
                    self.assertEqual(payload["branch"], "main")

    def test_publish_rejects_nonlatest_draft_and_prerelease(self):
        self.generate()
        for latest in ({"tag_name": "v3.2.0", "draft": False, "prerelease": False},
                       {"tag_name": "v3.1.0", "draft": True, "prerelease": False},
                       {"tag_name": "v3.1.0", "draft": False, "prerelease": True}):
            with patch.object(packages, "api", return_value=latest) as api, self.assertRaises(ValueError):
                packages.publish("scoop", self.output, "v3.1.0")
            self.assertEqual(api.call_count, 1)

    def test_publish_rejects_downgrade(self):
        self.generate()
        with patch.object(packages, "api", side_effect=[
            {"tag_name": "v3.1.0", "draft": False, "prerelease": False},
            {"sha": "sha", "content": base64.b64encode(b'{"version":"3.2.0"}').decode()},
        ]) as api, self.assertRaisesRegex(ValueError, "downgrade"):
            packages.publish("scoop", self.output, "v3.1.0")
        self.assertEqual(api.call_count, 2)
