#!/usr/bin/env python3
"""Restore a sealed audit engine from exact owner source and forward/inverse patches."""
import argparse
import hashlib
from pathlib import Path
import re
import subprocess
import tempfile
import os

SHA=re.compile(r"[a-f0-9]{40}")
OWNER="b63eed58c66386e6246ed503663f5459e3a4c486"

def hash_blob(p):
    data=p.read_bytes()
    return hashlib.sha1(b"blob "+str(len(data)).encode()+b"\0"+data).hexdigest()

def single(stage,pattern):
    paths=list(stage.glob(pattern))
    if len(paths)!=1 or not paths[0].is_file() or paths[0].is_symlink():
        raise SystemExit(f"expected one regular {pattern}")
    return paths[0]

def plain(p):
    return p.is_file() and not p.is_symlink()

def apply(src,change,dst):
    out=subprocess.run(
      ["patch","--batch","--forward","--fuzz=0","--no-backup-if-mismatch","-o",str(dst),str(src),str(change)],
      stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,
    )
    if out.returncode!=0 or not plain(dst):
        raise SystemExit(f"patch rejected: {out.stdout.strip()}")

def restore(owner,stage,to):
    if not plain(owner) or hash_blob(owner)!=OWNER:
        raise SystemExit("owner is not the pinned DF117/118 engine")
    status=stage/"run.exit"; stamp=stage/"raw/engine.blob"
    if not plain(status) or status.read_text().strip()!="0" or not plain(stamp):
        raise SystemExit("qualified stage receipt or expected engine blob missing")
    expect=stamp.read_text().strip()
    if not SHA.fullmatch(expect):
        raise SystemExit("invalid expected Git blob")
    cand=single(stage,"candidate-*.patch")
    rev=single(stage,"reverse-*.patch")
    if to.exists() or to.is_symlink():
        if not plain(to) or hash_blob(to)!=expect:
            raise SystemExit("refusing to replace a differing target")
        print(f"Kept exact {stage.name} source {expect}; no test or build.")
        return
    if not to.parent.is_dir() or to.parent.is_symlink():
        raise SystemExit("destination directory must exist and be regular")
    with tempfile.TemporaryDirectory(prefix=".restore-sealed-",dir=to.parent) as d:
        candidate=Path(d)/"candidate.go"
        control=Path(d)/"inverse.go"
        apply(owner,cand,candidate)
        if hash_blob(candidate)!=expect:
            raise SystemExit("candidate Git blob mismatch")
        apply(candidate,rev,control)
        if control.read_bytes()!=owner.read_bytes():
            raise SystemExit("inverse did not recover exact owner bytes")
        os.link(candidate,to)
    print(f"Restored exact {stage.name} source {expect}; no test or build.")

if __name__=="__main__":
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("owner",type=Path)
    parser.add_argument("stage",type=Path)
    parser.add_argument("target",type=Path)
    args=parser.parse_args()
    restore(args.owner,args.stage,args.target)
