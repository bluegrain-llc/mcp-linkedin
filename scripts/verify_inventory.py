#!/usr/bin/env python3
"""Verify public specification artifacts using Python's standard library only."""

import gzip
import hashlib
import json
from pathlib import Path


def verify(root: Path) -> dict:
    base = root / "docs/api"
    manifest = json.loads((base / "manifest.json").read_text())
    listed = set()
    for record in manifest["files"]:
        relative = record["path"]
        path = base / relative
        if path.resolve().parent != base.resolve() and base.resolve() not in path.resolve().parents:
            raise ValueError("Manifest path escapes the specification directory")
        if relative in listed or path.is_symlink():
            raise ValueError("Duplicate manifest entry or symlink")
        listed.add(relative)
        content = path.read_bytes()
        if (
            len(content) != record["bytes"]
            or hashlib.sha256(content).hexdigest() != record["sha256"]
        ):
            raise ValueError(f"Specification artifact differs from manifest: {relative}")
    actual = {
        str(path.relative_to(base))
        for path in base.rglob("*")
        if path.is_file() and path.name != "manifest.json"
    }
    if actual != listed:
        raise ValueError("Specification files and manifest entries differ")
    coverage = json.loads((base / "inventory/coverage.json").read_text())
    counts = {}
    for name, expected in coverage["counts"].items():
        path = base / "inventory" / f"{name}.jsonl.gz"
        with gzip.open(path, "rt", encoding="utf-8") as stream:
            count = sum(1 for line in stream if json.loads(line) is not None)
        if count != expected:
            raise ValueError(f"Inventory count differs from coverage: {name}")
        counts[name] = count
    return {"verified_files": len(listed), "inventory_counts": counts}


if __name__ == "__main__":
    print(json.dumps(verify(Path(__file__).resolve().parents[1])))
