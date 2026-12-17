#!/usr/bin/env python3
"""Preflight only: prevent a copied launcher skipping on another stage's receipt."""
import argparse
from pathlib import Path
import re
import subprocess
import shlex

p = argparse.ArgumentParser()
p.add_argument("stages", nargs="+")
p.add_argument("--root", type=Path, default=Path.cwd())
a = p.parse_args()
root = a.root.resolve()
for stage in a.stages:
    if not re.fullmatch(r"ma\d+", stage):
        raise SystemExit(f"invalid stage {stage!r}")
    run = root / stage / "run.sh"
    if not run.is_file() or run.is_symlink():
        raise SystemExit(f"{stage}: requires a regular launcher")
    subprocess.run(["bash", "-n", str(run)], check=True)
    source = run.read_text()
    guards = re.findall(r"^\s*test ! -f (ma\d+)/run\.exit \|\| exit 0\s*$",
                        source, flags=re.MULTILINE)
    if guards != [stage]:
        raise SystemExit(f"{stage}: wrong completion guard {guards!r}")
    # Where the launcher uses literal patch names, check that the
    # checksum command consumes those same forward and inverse files.
    fwd = re.findall(r">\.\./candidate-([a-z0-9-]+)\.patch\b", source)
    inv = re.findall(r">\.\./reverse-([a-z0-9-]+)\.patch\b", source)
    receipt = re.findall(r"sha256sum[^\n]*\.\./\{candidate,reverse\}-([a-z0-9-]+)\.patch\b", source)
    if len(fwd) == len(inv) == len(receipt) == 1 and not fwd == inv == receipt:
        raise SystemExit(f"{stage}: patch/checksum names disagree")
    written_mount_reports = set()
    for line in source.splitlines():
        if "storage-fstype.txt" not in line:
            continue
        line = line.strip()
        if line.startswith("findmnt ") and ">" in line:
            written_mount_reports.update(shlex.split(line.split(">", 1)[1]))
        elif line.startswith("grep -qx ext4 "):
            target = shlex.split(line)[-1]
            if target not in written_mount_reports:
                raise SystemExit(f"{stage}: ext4 guard has no preceding mount-report export")

print(f"verified {len(a.stages)} stage launchers")
