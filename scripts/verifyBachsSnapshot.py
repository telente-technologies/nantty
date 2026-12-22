#!/usr/bin/env python3
import hashlib
import json
import sys
from pathlib import Path

from snapshotBachsDocs import SEEDS


def verify(root: Path, required_urls=SEEDS):
    manifest = json.loads((root / "manifest.json").read_text(encoding="utf-8"))
    resources = manifest["resources"]
    if not resources or manifest["failures"] or manifest["remaining"]:
        raise ValueError("snapshot is incomplete")
    urls, files, total = set(), set(), 0
    for resource in resources:
        url, filename = resource["url"], resource["file"]
        expected = "bodies/" + hashlib.sha256(url.encode("utf-8")).hexdigest()
        if filename != expected or filename in files or url in urls:
            raise ValueError("invalid or duplicate snapshot entry")
        path = root / filename
        if path.is_symlink() or path.resolve().parent != (root / "bodies").resolve():
            raise ValueError("invalid snapshot path")
        body = path.read_bytes()
        if len(body) != resource["bytes"] or hashlib.sha256(body).hexdigest() != resource["sha256"]:
            raise ValueError("snapshot body integrity mismatch: " + url)
        urls.add(url)
        files.add(filename)
        total += len(body)
    if total != manifest["totalBytes"] or not set(required_urls).issubset(urls):
        raise ValueError("snapshot totals or required documents do not match")


if __name__ == "__main__":
    verify(Path(sys.argv[1]))
    print("Bachs snapshot integrity verified.")
