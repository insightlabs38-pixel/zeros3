#!/usr/bin/env python3
"""Identify the exact public GOROOT corpus selected by the ext4 packed holdout."""
import hashlib
import json
import os
from pathlib import Path
import sys


def lexical_files(root):
    # Go WalkDir sorts entries at each level and recurses at their ordered point.
    with os.scandir(root) as it:
        entries = sorted(it, key=lambda x: os.fsencode(x.name))
    for entry in entries:
        if entry.is_dir(follow_symlinks=False):
            yield from lexical_files(entry.path)
        elif entry.is_file(follow_symlinks=False) and entry.name.endswith(".go"):
            yield Path(entry.path)


def describe(goroot):
    tree = Path(goroot).resolve() / "src"
    total = 0
    rows = []
    for file in lexical_files(tree):
        if total >= 12 << 20:
            break
        data = file.read_bytes()
        if not data or len(data) > 512 << 10:
            continue
        path = file.relative_to(tree).as_posix()
        rows.append((path, len(data), hashlib.sha256(data).hexdigest()))
        total += len(data)
    payload = json.dumps(rows, separators=(",", ":"), ensure_ascii=True).encode("ascii")
    return dict(files=len(rows), bytes=total, corpus_sha256=hashlib.sha256(payload).hexdigest(),
                sampled_files=[row[0] for i, row in enumerate(rows) if i % 41 == 0])


if __name__ == "__main__":
    print(json.dumps(describe(sys.argv[1]), indent=2, sort_keys=True))
