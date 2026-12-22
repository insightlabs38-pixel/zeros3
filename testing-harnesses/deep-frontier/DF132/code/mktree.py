#!/usr/bin/env python3
"""mktree.py SRC OUT: <SRC>/<family>/<NN>/... -> <OUT>/tree/<family>/<NN>.zip, the tree layout of DF125's s3panel life lane"""
import sys, zipfile
from pathlib import Path
src, out = map(Path, sys.argv[1:3])
for v in sorted(p for p in src.glob("*/*") if p.is_dir()):
    d = out / "tree" / v.parent.name; d.mkdir(parents=True, exist_ok=True)
    with zipfile.ZipFile(d / (v.name + ".zip"), "w") as z:
        for f in sorted(p for p in v.rglob("*") if p.is_file()): z.write(f, f"m@{v.name}/{f.relative_to(v)}")
