import hashlib
import json
import tempfile
import unittest
from pathlib import Path

from verifyBachsSnapshot import verify


class SnapshotVerificationTest(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name)
        (self.root / "bodies").mkdir()
        self.url = "https://docs.bachs.io/llms.txt"
        body = b"documentation"
        filename = "bodies/" + hashlib.sha256(self.url.encode()).hexdigest()
        self.body = self.root / filename
        self.body.write_bytes(body)
        self.manifest = {"resources": [{"url": self.url, "file": filename, "bytes": len(body),
                         "sha256": hashlib.sha256(body).hexdigest()}],
                         "failures": [], "remaining": 0, "totalBytes": len(body)}
        self.save()

    def save(self):
        (self.root / "manifest.json").write_text(json.dumps(self.manifest))

    def test_valid_and_tampered_body(self):
        verify(self.root, [self.url])
        self.body.write_bytes(b"altered")
        with self.assertRaises(ValueError):
            verify(self.root, [self.url])

    def test_incomplete_and_missing_seed(self):
        with self.assertRaises(ValueError):
            verify(self.root, ["https://docs.bachs.io/missing"])
        self.manifest["remaining"] = 1
        self.save()
        with self.assertRaises(ValueError):
            verify(self.root, [self.url])

    def test_path_traversal_and_duplicates(self):
        original = self.manifest["resources"][0]
        original["file"] = "../outside"
        self.save()
        with self.assertRaises(ValueError):
            verify(self.root, [self.url])
        original["file"] = str(self.body.relative_to(self.root))
        self.manifest["resources"].append(original.copy())
        self.save()
        with self.assertRaises(ValueError):
            verify(self.root, [self.url])
