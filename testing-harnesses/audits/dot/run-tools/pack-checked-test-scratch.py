#!/usr/bin/env python3
"""Losslessly archive exact native binaries from completed alternate outputs."""
import argparse
import gzip
import hashlib
from pathlib import Path
import re
import runpy
import shutil

u=runpy.run_path(Path(__file__).with_name("pack-closed-engines.py"))
checked,durable=(u[k] for k in ("checked","durable"))

def names(stage,lane):
    if (not re.fullmatch(r"ma[0-9]{4}",stage.name) or stage.is_symlink()
        or (stage/"tmp").is_symlink() or (stage/"raw").is_symlink()
        or checked(stage/"run.exit").strip()!=b"0"):
        raise ValueError(f"not an exact closed stage: {stage}")
    p=stage/"tmp"/f"owner-{lane}.test.tmpfs-path"
    r=stage/"raw"/f"{lane}-binary.log.{lane}-binary-artifact.sha256"
    actual=Path(checked(p).decode().strip())
    if (not re.fullmatch(r"/tmp/zeros3-checked-test-output\.[A-Za-z0-9]{6}/owner-"+lane+r"\.test",str(actual))
        or actual.parent.is_symlink()):
        raise ValueError("unexpected alternate executable path")
    want=checked(r).decode().strip()
    if not re.fullmatch(r"[a-f0-9]{64}",want):
        raise ValueError("missing executable fingerprint")
    return actual,actual.with_name(actual.name+".gz"),want

def verify(data,want):
    if hashlib.sha256(data).hexdigest()!=want:raise ValueError("alternate executable checksum mismatch")

def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("--restore")
    p.add_argument("--lane",choices=("focus","race"),default="race")
    p.add_argument("--min-free",type=int,default=640<<20)
    x=p.parse_args()
    if x.restore:
        stage=Path(x.restore)
        if stage.name!=x.restore:raise ValueError(x.restore)
        actual,arch,want=names(stage,x.lane)
        data=checked(actual) if actual.exists() else gzip.decompress(checked(arch))
        verify(data,want)
        if not actual.exists():
            durable(actual,data,False)
            actual.chmod(0o755)
        print(f"{stage}: exact {x.lane} restored")
        return
    if x.min_free<0:raise ValueError(x.min_free)
    for stage in sorted(Path(".").glob("ma[0-9][0-9][0-9][0-9]")):
        free=shutil.disk_usage("/tmp").free
        if free>=x.min_free or free < 72<<20:break
        if not (stage/"tmp"/f"owner-{x.lane}.test.tmpfs-path").is_file() or not (stage/"run.exit").is_file():continue
        if checked(stage/"run.exit").strip()!=b"0":continue
        actual,arch,want=names(stage,x.lane)
        if not actual.exists():continue
        data=checked(actual)
        if len(data)>100<<20:raise ValueError("unexpected alternate executable size")
        verify(data,want)
        if not arch.exists():durable(arch,data,True)
        if gzip.decompress(checked(arch))!=data or checked(actual)!=data:
            raise ValueError("original retained after failed roundtrip")
        actual.unlink()
        print(f"{stage}: checked scratch {x.lane} archive saved {len(data)-arch.stat().st_size} bytes")
if __name__=="__main__":main()
