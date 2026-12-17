#!/usr/bin/env python3
"""Move two known verified, old cross-build archives off scratch if ext4 has room."""
from pathlib import Path
import gzip
import hashlib
import os
import re
import shutil
import tempfile

def digest(path, raw=False):
    opened=open(path,"rb") if raw else gzip.open(path,"rb")
    with opened as f:return hashlib.file_digest(f,"sha256").hexdigest()

def main():
    moved=0
    for stage in ("ma4380","ma4382"):
        d=Path(stage)
        if d.is_symlink() or (d/"tmp").is_symlink() or (d/"run.exit").read_text().strip()!="0":
            raise ValueError(stage)
        for arch in ("amd64","arm64"):
            dest=d/"tmp"/f"build-{arch}.gz"
            if not dest.is_symlink():continue
            src=Path(os.readlink(dest))
            label=f"linux-{arch}"
            want=(d/"raw"/f"{label}.log.{label}-artifact.sha256").read_text().strip()
            if not re.fullmatch(rf"/tmp/zeros3-verified-builds\.[A-Za-z0-9]{{6}}/{stage}/build-{arch}\.gz",str(src)):
                raise ValueError(src)
            if (src.is_symlink() or not src.is_file() or src.parent.is_symlink() or
                src.parent.parent.is_symlink() or not re.fullmatch(r"[0-9a-f]{64}",want)):
                raise ValueError(src)
            if shutil.disk_usage(dest.parent).free<src.stat().st_size+(225<<20):
                print(f"Kept {stage} {arch} scratch archive (protect ext4 headroom).")
                continue
            refs=[p for p in Path(".").glob("ma[0-9][0-9][0-9][0-9]/tmp/build-*.gz")
                  if p.is_symlink() and Path(os.readlink(p))==src]
            if refs!=[dest] or digest(src)!=want:
                raise ValueError(f"archive or references changed: {stage} {arch}")
            fd,tmp=tempfile.mkstemp(dir=dest.parent,prefix=".cross-rehome.")
            try:
                with os.fdopen(fd,"wb") as z,src.open("rb") as f:
                    shutil.copyfileobj(f,z);z.flush();os.fsync(z.fileno())
                assert digest(tmp,True)==digest(src,True) and digest(tmp)==want
                assert dest.is_symlink() and Path(os.readlink(dest))==src
                os.replace(tmp,dest)
                fd=os.open(dest.parent,os.O_RDONLY|os.O_DIRECTORY)
                try:os.fsync(fd)
                finally:os.close(fd)
                assert digest(dest)==want
                n=src.stat().st_size
                src.unlink()
                moved+=n
                print(f"{stage} {arch}: preserved exact archive, released {n} scratch bytes")
            finally:
                Path(tmp).unlink(missing_ok=True)
    print(f"Released {moved} scratch bytes without deleting native receipts.")
if __name__=="__main__":main()
