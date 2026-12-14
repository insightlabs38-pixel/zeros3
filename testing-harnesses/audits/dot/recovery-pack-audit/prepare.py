#!/usr/bin/env python3
"""Prepare a private ZeroS3 pack audit workspace, without running engines or tests."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import tempfile

p = argparse.ArgumentParser(description=__doc__)
p.add_argument("source_tar", type=Path)
p.add_argument("archive_fixtures", type=Path)
p.add_argument("goroot", type=Path)
p.add_argument("workspace", type=Path)
a = p.parse_args()
kit = Path(__file__).resolve().parent
audit = kit.parent
root = a.workspace.resolve()
goroot = a.goroot.resolve()
assert root != audit.resolve() and root != goroot
pins = json.loads((kit / "queue-inputs.json").read_text())


def sha256(path):
    with path.open("rb") as f:
        return hashlib.file_digest(f, "sha256").hexdigest()


def git_blob(path):
    with path.open("rb") as f:
        h = hashlib.sha1(f"blob {path.stat().st_size}\0".encode())
        while b := f.read(1 << 20):
            h.update(b)
    return h.hexdigest()


def check_dest(dst, expected):
    if dst.is_symlink() or (dst.exists() and (not dst.is_file() or sha256(dst) != expected)):
        raise SystemExit("will not replace divergent existing input: " + str(dst))


items = []
for dst, spec in pins["inputs"].items():
    src = audit / spec["source"]
    if git_blob(src) != spec["blob"]:
        raise SystemExit("unexpected audit blob: " + spec["source"])
    items.append((src, root / dst, sha256(src)))
for line in (audit / "ma2777/raw/archive-input.sha256").read_text().splitlines():
    expected, rel = line.split()
    if not re.fullmatch(r"lr803/fixture/libarchive-3\.8\.[789]\.tar\.gz", rel):
        raise SystemExit("unexpected archive fixture: " + rel)
    src = a.archive_fixtures / Path(rel).name
    if sha256(src) != expected:
        raise SystemExit("unexpected archive fixture digest: " + src.name)
    items.append((src, root / rel, expected))

if not (goroot / "bin/go").is_file() or not (goroot / "VERSION").is_file():
    raise SystemExit("provide the official Go 1.27.0 distribution")
if (goroot / "VERSION").read_text().splitlines()[0] != "go1.27.0":
    raise SystemExit("unexpected Go version")

# Existing launch scripts infer toolchain/cache from the workspace's parent.
goalias = root.parent / "toolchain/go"
if goalias.exists() or goalias.is_symlink():
    if goalias.resolve() != goroot:
        raise SystemExit("existing toolchain path does not resolve to the given distribution")
for _,dst,digest in items:
    check_dest(dst,digest)

srcroot = root / "ma2729/src"
subprocess.run([sys.executable, str(kit/"check-root.py"), str(a.source_tar), str(srcroot)],check=True)
base = srcroot / "zeros3.go"
items.append((base, root / "ma2667/stage/baseline.go", sha256(base)))
check_dest(items[-1][1], items[-1][2])

for src,dst,digest in items:
    if dst.exists():
        continue
    dst.parent.mkdir(parents=True, exist_ok=True)
    # Write before linking into place; a reconnect sees either full bytes or no file.
    with tempfile.NamedTemporaryFile(dir=dst.parent, delete=False) as f, src.open("rb") as sf:
        partial = Path(f.name)
        while data := sf.read(1 << 20):
            f.write(data)
    try:
        if sha256(partial) != digest:
            raise SystemExit("copied bytes changed: " + str(src))
        os.link(partial,dst)
    finally:
        partial.unlink()
goalias.parent.mkdir(parents=True, exist_ok=True)
if not goalias.exists():
    goalias.symlink_to(goroot, target_is_directory=True)
# A later stage is discoverable from its immutable input path. The
# historical range remains valid for checkpoints that have no inputs here.
stages = {f"ma{i}" for i in range(2814, 2854)}
stages.update(
    Path(dst).parts[0] for dst in pins["inputs"]
    if re.fullmatch(r"(?:ma|lr)[0-9]{1,5}", Path(dst).parts[0])
)
for stage in sorted(stages):
    for d in ("raw", "tmp", "src", "owner", "broad", "scoped", "expected"):
        (root / stage / d).mkdir(parents=True, exist_ok=True)
(root / "ma2567/tmp").mkdir(parents=True, exist_ok=True)
(root.parent / "cache").mkdir(parents=True, exist_ok=True)
print(f"Workspace ready with {len(items)} verified inputs. No native phases run.")
