#!/usr/bin/env python3
"""Preflight only: prevent a copied launcher skipping on another stage's receipt."""
import argparse
from pathlib import Path
import re
import subprocess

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
    guards = re.findall(r"^\s*test ! -f (ma\d+)/run\.exit \|\| exit 0\s*$",
                        run.read_text(), flags=re.MULTILINE)
    if guards != [stage]:
        raise SystemExit(f"{stage}: wrong completion guard {guards!r}")
print(f"verified {len(a.stages)} stage launchers")
