#!/usr/bin/env python3
"""Compose five verified edits before a single independent native producer stamp."""
import hashlib
import json
from pathlib import Path
import subprocess
import sys

base,out,stock=map(lambda x:Path(x).resolve(),sys.argv[1:])
root=Path(__file__).resolve().parent.parent
pins=json.loads((root/"ma5044/generator-pins.json").read_text())
names=["ma5000","ma5014","ma5002","ma5032","ma5038"]
assert set(pins)=={x+"/generate.py" for x in names+["ma5024"]}
for p,h in pins.items():
    assert hashlib.sha256((root/p).read_bytes()).hexdigest()==h,p
assert base.is_file() and not out.exists() and not stock.exists()
prev=base
for n,m in enumerate(names):
    dst=out.with_name(f".{out.name}.compose-{n}")
    assert not dst.exists()
    extra=[str(stock)] if m=="ma5000" else []
    subprocess.run([sys.executable,str(root/m/"generate.py"),str(prev),str(dst),*extra],cwd=root,check=True)
    if prev!=base:prev.unlink()
    prev=dst
assert hashlib.sha256(prev.read_bytes()).hexdigest()=="19d6431b05d26d5cc808ab4db6a00fc2cf45164219ab5e5f77bfceaa80e48442"
assert hashlib.sha256(stock.read_bytes()).hexdigest()=="9996cad099f3737465a36f01425a67ac7c46fac430fd11286baea3530b2ca757"
prev.replace(out)
