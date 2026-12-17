#!/usr/bin/env python3
"""Losslessly archive generated, stamped engine copies from closed stages."""
import argparse
import gzip
import hashlib
import os
from pathlib import Path
import re
import tempfile

def blob(data):
    return hashlib.sha1(b"blob " + str(len(data)).encode() + b"\0" + data).hexdigest()

def checked(path):
    if path.is_symlink() or not path.is_file():
        raise ValueError(f"not a regular local file: {path}")
    return path.read_bytes()

def durable(path, data, compress):
    fd,tmp = tempfile.mkstemp(prefix=".engine-", dir=path.parent)
    tmp=Path(tmp)
    try:
        with os.fdopen(fd, "wb") as f:
            if compress:
                with gzip.GzipFile(filename="", fileobj=f, mode="wb", compresslevel=1, mtime=0) as z:
                    z.write(data)
            else:
                f.write(data)
            f.flush()
            os.fsync(f.fileno())
        out = gzip.decompress(checked(tmp)) if compress else checked(tmp)
        if out != data:
            raise ValueError(f"round trip mismatch: {path}")
        os.link(tmp, path)
        parent=os.open(path.parent,os.O_RDONLY | os.O_DIRECTORY)
        try: os.fsync(parent)
        finally: os.close(parent)
    finally:
        tmp.unlink(missing_ok=True)

def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("--restore",action="store_true")
    p.add_argument("stages",nargs="+")
    a=p.parse_args()
    for name in a.stages:
        if not re.fullmatch(r"ma[0-9]{4}",name):
            raise ValueError(f"unexpected stage: {name}")
        stage=Path(name)
        if stage.is_symlink() or (stage/"src").is_symlink() or checked(stage/"run.exit").strip()!=b"0":
            raise ValueError(f"not a closed generated stage: {stage}")
        want=checked(stage/"raw/engine.blob").decode().strip()
        if not re.fullmatch(r"[a-f0-9]{40}", want):
            raise ValueError(f"missing exact Git blob receipt: {stage}")
        names={}
        for row in checked(stage/"raw/build-patches.sha256").decode().splitlines():
            found=re.fullmatch(r"([a-f0-9]{64})  \.\./((?:candidate|reverse)-[\w.-]+\.patch)",row)
            if found:
                h,path=found.groups()
                if hashlib.sha256(checked(stage/path)).hexdigest()!=h:
                    raise ValueError(f"changed patch: {stage/path}")
                names[path.split("-")[0]]=path
        if set(names)!={"candidate","reverse"}:
            raise ValueError(f"both checked patches required: {stage}")
        source=stage/"src/zeros3.go"
        archive=source.with_suffix(".go.gz")
        if a.restore:
            if source.exists():
                if blob(checked(source))!=want:raise ValueError(f"wrong source: {source}")
                continue
            data=gzip.decompress(checked(archive))
            if blob(data)!=want:raise ValueError(f"wrong archived bytes: {archive}")
            durable(source,data,False)
            print(f"restored {source} ({want})")
        else:
            if not source.exists():
                if blob(gzip.decompress(checked(archive)))!=want:raise ValueError(f"wrong archived bytes: {archive}")
                continue
            src=checked(source)
            if blob(src)!=want:raise ValueError(f"wrong source: {source}")
            if not archive.exists(): durable(archive,src,True)
            if gzip.decompress(checked(archive))!=src or checked(source)!=src:
                raise ValueError(f"original retained after comparison: {archive}")
            source.unlink()
            print(f"archived {source} ({want}, saved {len(src)-archive.stat().st_size})")
if __name__=="__main__": main()
