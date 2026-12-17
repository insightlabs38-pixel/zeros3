#!/usr/bin/env python3
"""Archive byte-exact generated source copies of older closed experiments."""
import argparse
import gzip
import hashlib
import json
from pathlib import Path
import re
import runpy
import shutil

helpers=runpy.run_path(Path(__file__).with_name("pack-closed-engines.py"))
checked,durable,blob=(helpers[x] for x in ("checked","durable","blob"))

def digest(data):
    return {"git_blob":blob(data),"sha256":hashlib.sha256(data).hexdigest(),"size":len(data)}

def ready(root):
    if not re.fullmatch(r"ma[0-9]{4}",root.name) or not 2000<=int(root.name[2:])<4700:
        return False
    if root.is_symlink() or (root/"src").is_symlink() or (root/"raw").is_symlink():
        return False
    for file in ("run.exit","run.sh"):
        p=root/file
        if p.is_symlink() or not p.is_file():
            return False
    if checked(root/"run.exit").strip()!=b"0" or (root/"raw/engine.blob").exists():
        return False
    launcher=checked(root/"run.sh")
    if b"zeros3.go" not in launcher or b"src" not in launcher:
        return False
    return any(not p.is_symlink() and p.is_file() and p.stat().st_size<2<<20 and
               b"PASS" in checked(p).splitlines() for p in (root/"raw").glob("*.log"))

def pack(root, restore=False):
    s=root/"src/zeros3.go"
    z=s.with_suffix(".go.gz")
    r=s.with_suffix(".go.original.json")
    if restore:
        expected=json.loads(checked(r))
        data=checked(s) if s.exists() else gzip.decompress(checked(z))
        if digest(data)!=expected:raise ValueError(f"archive receipt mismatch: {root}")
        if not s.exists():durable(s,data,False)
        print(f"restored {root} ({expected['git_blob']})")
        return 0
    if not s.exists():return 0
    data=checked(s)
    expected=digest(data)
    if not z.exists():durable(z,data,True)
    if gzip.decompress(checked(z))!=data or checked(s)!=data:
        raise ValueError(f"retained original after mismatch: {root}")
    if not r.exists():durable(r,(json.dumps(expected)+"\n").encode(),False)
    if json.loads(checked(r))!=expected:raise ValueError(f"prior receipt mismatch: {root}")
    s.unlink()
    return len(data)-z.stat().st_size

def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("--min-free",type=int,default=0)
    p.add_argument("--limit",type=int,default=1)
    p.add_argument("--restore")
    p.add_argument("--dry-run",action="store_true")
    a=p.parse_args()
    if a.restore:
        root=Path(a.restore)
        if a.restore!=root.name or not ready(root):raise ValueError(root)
        return pack(root,True)
    if not 0<=a.limit<=500 or a.min_free<0:raise ValueError("invalid bounds")
    done=total=0
    for root in sorted(Path(".").glob("ma[0-9][0-9][0-9][0-9]")):
        if done>=a.limit or (not a.dry_run and a.min_free and shutil.disk_usage(".").free>=a.min_free):
            break
        src=root/"src/zeros3.go"
        if src.is_symlink() or not src.is_file() or not ready(root):
            continue
        size=src.stat().st_size
        change=size if a.dry_run else pack(root)
        done+=1
        total+=change
        if done<=2:print(f"{root}: {change} bytes")
    print(f"{'original source occupied' if a.dry_run else 'lossless reclaimed'}: {total} bytes across {done} experiments")
if __name__=="__main__":main()
