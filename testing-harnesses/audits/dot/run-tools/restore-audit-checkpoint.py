#!/usr/bin/env python3
"""Install verified, immutable audit artifacts without running any tests."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import tempfile

REF = re.compile(r"[0-9a-f]{40}")
PATH = re.compile(r"(?:DF84-85-AUDIT-HANDOFF\.md|(?:run-tools|ma\d{4}|lr\d{3,4})(?:/[A-Za-z0-9_.-]+)+)")
PREFIX = "https://raw.githubusercontent.com/insightlabs38-pixel/zeros3"
AUDIT = "testing-harnesses/audits/dot"


def digest(data):
    return hashlib.sha1(b"blob " + str(len(data)).encode() + b"\0" + data).hexdigest()


def ensure_parent(root, parts):
    for element in parts:
        root = root / element
        root.mkdir(exist_ok=True)
        if root.is_symlink() or not root.is_dir():
            raise SystemExit(f"not a plain directory: {root}")
    return root


def restore(manifest, dest, source=None):
    spec = json.loads(manifest.read_text())
    revision, entries = spec["audit_revision"], spec["files"]
    if not REF.fullmatch(revision) or not entries or len(entries) > 512:
        raise SystemExit("an immutable audit commit with at most 512 files is required")
    wanted = {}
    for row in entries:
        name, expected = row["path"], row["git_blob"]
        if not PATH.fullmatch(name) or any(p in (".", "..") for p in name.split("/")) or not REF.fullmatch(expected) or name in wanted:
            raise SystemExit(f"unexpected or duplicated manifest entry: {name}")
        wanted[name] = expected
    dest.mkdir(parents=True, exist_ok=True)
    if dest.is_symlink() or not dest.is_dir():
        raise SystemExit("destination must be a plain directory")
    dest = dest.resolve()
    for name, expected in wanted.items():
        parts = name.split("/")
        parent = ensure_parent(dest, parts[:-1])
        out = parent / parts[-1]
        if out.is_symlink() or (out.exists() and (not out.is_file() or digest(out.read_bytes()) != expected)):
            raise SystemExit(f"will not overwrite a different file: {name}")
        if out.exists():
            continue
        if source is not None:
            data = (source / name).read_bytes()
        else:
            url = f"{PREFIX}/{revision}/{AUDIT}/{name}"
            data = subprocess.check_output(["curl", "-fsSL", "--connect-timeout", "12", "--max-time", "35", "--retry", "1", url])
        if digest(data) != expected:
            raise SystemExit(f"Git blob mismatch: {name}")
        with tempfile.NamedTemporaryFile(dir=parent, delete=False) as t:
            tmp = Path(t.name)
            t.write(data)
        try:
            os.link(tmp, out)
        finally:
            tmp.unlink(missing_ok=True)
    print(f"Verified {len(wanted)} audit artifacts at {revision}; no tests, builds or Git writes.")


if __name__ == "__main__":
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("manifest", type=Path)
    p.add_argument("destination", type=Path)
    p.add_argument("--source-tree", type=Path, help="use a local copy of the audit tree instead of GitHub")
    a = p.parse_args()
    restore(a.manifest, a.destination, a.source_tree)
