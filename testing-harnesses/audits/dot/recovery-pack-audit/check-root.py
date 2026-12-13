#!/usr/bin/env python3
"""Verify or restore the pinned root Go source. Does not fetch or run tests."""
from argparse import ArgumentParser
from hashlib import sha1
import json
import os
from pathlib import Path
import re
import tarfile
import tempfile

parser = ArgumentParser(description=__doc__)
parser.add_argument("archive", type=Path)
parser.add_argument("destination", type=Path)
parser.add_argument("--verify-only", action="store_true")
a = parser.parse_args()
spec = json.loads((Path(__file__).parent / "root-manifest.json").read_text())
files = spec["files"]
if (not re.fullmatch(r"[0-9a-f]{40}", spec["revision"])
    or files.get("zeros3.go") != spec["engine"]
    or any(not re.fullmatch(r"go\.mod|zeros3\.go|[A-Za-z0-9_.-]+_test\.go", p)
        or not re.fullmatch(r"[0-9a-f]{40}", h) for p, h in files.items())):
    raise SystemExit("invalid manifest")
prefix = "zeros3-" + spec["revision"] + "/"
sources = {}
with tarfile.open(a.archive, "r:gz") as ar:
    for entry in ar:
        if not entry.name.startswith(prefix):
            continue
        name = entry.name[len(prefix):]
        if name not in files:
            continue
        if name in sources or not entry.isfile():
            raise SystemExit("unexpected archive member " + name)
        data = ar.extractfile(entry).read()
        ident = sha1(f"blob {len(data)}\0".encode() + data).hexdigest()
        if ident != files[name]:
            raise SystemExit("Git blob mismatch: " + name)
        sources[name] = data
if sources.keys() != files.keys():
    raise SystemExit("incomplete pinned source archive")
# Preflight the entire destination before writing any missing input.
for name, body in sources.items():
    p = a.destination / name
    if p.is_symlink() or (p.exists() and (not p.is_file() or p.read_bytes() != body)):
        raise SystemExit("will not replace divergent existing input " + name)
    if a.verify_only and not p.is_file():
        raise SystemExit("missing pinned input " + name)
if not a.verify_only:
    a.destination.mkdir(parents=True, exist_ok=True)
    for name, body in sources.items():
        p = a.destination / name
        if p.exists():
            continue
        with tempfile.NamedTemporaryFile(dir=a.destination, delete=False) as f:
            f.write(body)
        try:
            os.link(f.name, p)
        finally:
            os.unlink(f.name)
print(f"Verified {len(sources)} pinned Git blobs, including {spec['engine']}")
