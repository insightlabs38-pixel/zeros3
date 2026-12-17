#!/usr/bin/env python3
"""Archive only redundant generated precursor inputs of already-closed stamps."""
import argparse
import gzip
import hashlib
import json
from pathlib import Path
import re
import runpy
import shutil

u=runpy.run_path(Path(__file__).with_name("pack-closed-engines.py"))
checked,durable,blob=(u[k] for k in ("checked","durable","blob"))

def sha(data):
    return hashlib.sha256(data).hexdigest()

def stamp_pin(stage):
    mark=checked(stage/"raw/stamp.log.stamp.sha256").decode().split()
    if len(mark)!=2 or not all(re.fullmatch(r"[a-f0-9]{64}",k) for k in mark):
        raise ValueError("stamp receipt malformed")
    raw=checked(stage/"raw/stamp.log")
    if sha(raw)!=mark[1] or b"PASS" not in raw.splitlines():
        raise ValueError("stamp log changed")
    pin=checked(stage/"raw/engine.blob.stamp-input.sha256").decode().strip()
    eng=checked(stage/"raw/engine.blob").decode().strip()
    if not re.fullmatch(r"[a-f0-9]{64}",pin) or not re.fullmatch(r"[a-f0-9]{40}",eng):
        raise ValueError("stamp pins malformed")
    return {"stamp_input":pin,"stamp_output":eng,"stamp_log":mark[1]}

def eligible(stage):
    return (re.fullmatch(r"ma[0-9]{4}",stage.name) and 4300<=int(stage.name[2:])<4920
            and not stage.is_symlink()
            and all((stage/p).is_dir() and not (stage/p).is_symlink() for p in ("tmp","raw"))
            and (stage/"run.exit").is_file() and checked(stage/"run.exit").strip()==b"0"
            and all((stage/"raw"/p).is_file() and not (stage/"raw"/p).is_symlink()
                    for p in ("engine.blob","engine.blob.stamp-input.sha256","stamp.log","stamp.log.stamp.sha256")))

def archive(stage,restore):
    pin=stamp_pin(stage)
    p=stage/"tmp/producer-precursor.go"
    z=p.with_name(p.name+".gz")
    r=p.with_name(p.name+".original.json")
    if restore:
        data=checked(p) if p.exists() else gzip.decompress(checked(z))
    else:
        data=checked(p)
    if len(data)>8<<20 or not data.startswith(b"package main") and b"\npackage main" not in data[:32768]:
        raise ValueError(f"unexpected precursor: {p}")
    record={**pin,"git_blob":blob(data),"sha256":sha(data),"size":len(data)}
    if restore:
        if json.loads(checked(r))!=record:raise ValueError(f"wrong precursor archive: {p}")
        if not p.exists():durable(p,data,False)
        return 0
    if not z.exists():durable(z,data,True)
    if not r.exists():durable(r,(json.dumps(record,sort_keys=True)+"\n").encode(),False)
    if gzip.decompress(checked(z))!=data or json.loads(checked(r))!=record or checked(p)!=data:
        raise ValueError(f"original retained after mismatch: {p}")
    p.unlink()
    return max(0,len(data)-z.stat().st_size)

def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("--dry-run",action="store_true")
    p.add_argument("--restore")
    p.add_argument("--min-free",type=int,default=750<<20)
    p.add_argument("--limit",type=int,default=100)
    cfg=p.parse_args()
    if cfg.restore:
        path=Path(cfg.restore)
        if cfg.restore!=path.name or not eligible(path):raise ValueError(cfg.restore)
        archive(path,True);return
    if not 0<=cfg.limit<=250 or cfg.min_free<0:raise ValueError("invalid bounds")
    total=count=0
    for stage in sorted(Path(".").glob("ma[0-9][0-9][0-9][0-9]")):
        if count>=cfg.limit or not cfg.dry_run and shutil.disk_usage(".").free>=cfg.min_free:break
        src=stage/"tmp/producer-precursor.go"
        if not src.is_file() or src.is_symlink() or not eligible(stage):continue
        total+=src.stat().st_size if cfg.dry_run else archive(stage,False)
        count+=1
    print(f"{'original bytes' if cfg.dry_run else 'bytes reclaimed'}: {total} across {count} closed precursors")
if __name__=="__main__":main()
