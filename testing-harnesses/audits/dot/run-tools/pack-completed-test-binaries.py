#!/usr/bin/env python3
"""Losslessly pack only fingerprinted, completed audit test executables."""
import argparse
import gzip
import hashlib
import os
import re
import shutil
import tempfile
from pathlib import Path

def digest(fd):
    h=hashlib.sha256()
    for part in iter(lambda:fd.read(131072), b""):h.update(part)
    return h.hexdigest()

def main():
    p=argparse.ArgumentParser()
    p.add_argument("--restore",action="store_true")
    p.add_argument("--lane",action="append",choices=("focus","race","linux-amd64","linux-arm64","stock-retire-binary","probe"))
    p.add_argument("stages",nargs="+")
    cfg=p.parse_args()
    for stage in cfg.stages:
        if not re.fullmatch(r"(?:ma|lr)[0-9]{4}",stage):raise ValueError(stage)
        root=Path(stage)
        if (root/"run.exit").read_text().strip()!="0":
            raise ValueError(f"not completed: {stage}")
        for lane in cfg.lane or ("focus","race"):
            if (lane=="probe")!=stage.startswith("lr"):
                raise ValueError(f"incompatible stage/phase: {stage} {lane}")
            label=lane+"-binary" if lane in ("focus","race","probe") else lane
            rec=root/"raw"/f"{label}.log.{label}-artifact.sha256"
            want=rec.read_text().strip()
            if not re.fullmatch(r"[0-9a-f]{64}",want):raise ValueError(rec)
            if lane.startswith("linux-"):
                names=[root/"tmp"/("build-"+lane.removeprefix("linux-"))]
            elif lane=="probe":
                names=[root/"tmp"/"probe.test"]
            elif lane=="stock-retire-binary":
                names=[root/"tmp"/"owner-retire-stock.test"]
            elif (stage=="ma4956" and lane=="focus" and
                  (root/"raw"/"normal-lane.txt").is_file() and
                  (root/"raw"/"normal-lane.txt").read_text().strip()=="legacy"):
                # The regular focus phase binds the new geometry target.
                # owner-focus.test.gz is separately pinned by the legacy proof.
                names=[root/"tmp"/"focus.test"]
            else:
                names=[root/"tmp"/f"owner-{lane}.test",root/"tmp"/f"{lane}.test"]
            present=[x for x in names if x.is_file() or x.with_name(x.name+".gz").is_file()]
            if len(present)!=1:raise ValueError(f"ambiguous or missing binary {stage} {lane}")
            binary=present[0]
            archived=binary.with_name(binary.name+".gz")
            if binary.is_symlink():raise ValueError(f"not a standalone binary path: {binary}")
            if archived.is_symlink():
                target=Path(os.readlink(archived))
                base=re.escape(archived.name)
                if (not re.fullmatch(r"/tmp/zeros3-fingerprinted-tests\.[A-Za-z0-9]{6}/"+base,str(target))
                or target.is_symlink() or not target.is_file()):
                    raise ValueError(f"missing or unexpected exact archive target: {archived}")
            if cfg.restore:
                if binary.exists():
                    with binary.open("rb") as src:
                        if digest(src)!=want:raise ValueError(f"binary differs: {binary}")
                    continue
                tmp=binary.with_suffix(".restore")
                with gzip.open(archived,"rb") as src,tmp.open("xb") as dst:shutil.copyfileobj(src,dst)
                with tmp.open("rb") as src:
                    if digest(src)!=want:raise ValueError(f"restored checksum differs: {tmp}")
                tmp.chmod(0o755)
                tmp.rename(binary)
                print(f"restored {binary} at {want}")
            else:
                if archived.exists():
                    with gzip.open(archived,"rb") as src:
                        if digest(src)!=want:raise ValueError(f"existing archive differs: {archived}")
                else:
                    with binary.open("rb") as src:
                        if digest(src)!=want:raise ValueError(f"original checksum differs: {binary}")
                    # Compress on temporary storage first. On a nearly
                    # full target don't start a copy that cannot fit.
                    with tempfile.TemporaryDirectory(prefix="zeros3-pack-completed-") as d:
                        scratch=Path(d)/"test.gz"
                        with binary.open("rb") as src,scratch.open("xb") as out:
                            with gzip.GzipFile(filename="",fileobj=out,mode="wb",compresslevel=1,mtime=0) as dst:
                                shutil.copyfileobj(src,dst)
                        with gzip.open(scratch,"rb") as src:
                            if digest(src)!=want:raise ValueError(f"archive checksum differs: {scratch}")
                        if shutil.disk_usage(binary.parent).free < scratch.stat().st_size+(12<<20):
                            print(f"not enough room to atomically pack {binary}; original retained")
                            continue
                        tmp=archived.with_suffix(".gz.part")
                        try:
                            shutil.copyfile(scratch,tmp)
                            with gzip.open(tmp,"rb") as src:
                                if digest(src)!=want:raise ValueError(f"copied archive checksum differs: {tmp}")
                            with tmp.open("rb") as src:
                                os.fsync(src.fileno())
                            tmp.rename(archived)
                            parent = os.open(archived.parent, os.O_RDONLY | os.O_DIRECTORY)
                            try:
                                os.fsync(parent)
                            finally:
                                os.close(parent)
                        finally:
                            if tmp.exists():tmp.unlink()

                if binary.exists():
                    old=binary.stat().st_size
                    binary.unlink()
                    print(f"packed {binary}: {old} to {archived.stat().st_size} bytes at {want}")

if __name__=="__main__":main()
