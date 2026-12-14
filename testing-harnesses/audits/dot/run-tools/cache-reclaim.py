#!/usr/bin/env python3
"""Trim only stale compiler cache entries; invoke while holding the native lock."""
import argparse
import os
from pathlib import Path
import re
import shutil
import time

p=argparse.ArgumentParser(description=__doc__)
p.add_argument("cache",type=Path)
p.add_argument("--min-free",type=int,default=3500<<20)
p.add_argument("--age-hours",type=float,default=18)
p.add_argument("--dry-run",action="store_true")
a=p.parse_args()
root=a.cache.resolve(strict=True)
if root.name!="cache" or a.cache.is_symlink() or a.min_free<0 or a.age_hours<0:
    raise SystemExit("expected the audit's dedicated Go cache directory")
now=time.time()
free=shutil.disk_usage(root).free
# Native stages are serialized. Near exhaustion, release older, rebuildable
# compiler objects before a fresh compile grows its temporary directory.
# Phase receipts, source, fixtures and binaries are outside this cache.
age=min(a.age_hours,.38) if free<(1500<<20) else a.age_hours
if free<a.min_free:
    cand=[]
    for sub in root.iterdir():
        if not re.fullmatch(r"[0-9a-f]{2}",sub.name) or sub.is_symlink() or not sub.is_dir():
            continue
        for f in sub.iterdir():
            if not re.fullmatch(r"[0-9a-f]{64}-[ad]",f.name) or not f.name.startswith(sub.name):
                continue
            try:
                s=f.lstat()
            except FileNotFoundError:
                continue
            recent=max(s.st_atime,s.st_mtime)
            if f.is_symlink() or not f.is_file() or now-recent<age*3600:
                continue
            cand.append((recent,s.st_blocks*512,s.st_dev,s.st_ino,s.st_mtime_ns,f))
    removed=0
    total=0
    for _,size,dev,ino,mt,f in sorted(cand):
        if free+total>=a.min_free:
            break
        try:
            s=f.lstat()
            if (s.st_dev,s.st_ino,s.st_mtime_ns)!=(dev,ino,mt) or time.time()-max(s.st_atime,s.st_mtime)<age*3600:
                continue
            if not a.dry_run:
                os.unlink(f)
            total+=size
            removed+=1
        except FileNotFoundError:
            continue
    print(f"Compiler cache {'would reclaim' if a.dry_run else 'reclaimed'} {total} bytes across {removed} stale entries.")
