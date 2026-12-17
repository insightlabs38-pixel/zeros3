#!/usr/bin/env python3
"""Share only explicitly allowlisted exact, completed gzip archives."""
import fcntl
import gzip
import hashlib
import json
import os
from pathlib import Path
import stat

GROUPS = [
    (("ma2510", "ma2527", "ma2549", "ma2557", "ma2567"), "official-updater.gz",
     "tmp/official-updater.archive.sha256",
     "a2dad7ca89a9cf18dfa38fcba7030df07530f37aab910395bec228d362ffb3e0",
     "c5b17bfc197d0021a40e27e8c3da298bc42ee646b05492c801064f52719a5040"),
    (("ma4880", "ma4896"), "owner-retire-stock.test.gz",
     "raw/stock-retire-binary.log.stock-retire-binary-artifact.sha256",
     "00e6116b2638fddcc90a6cdf0dc6fda700de05a1063b93d34993234e4fee5f74",
     "1bb36874070efa621ff237b4d3cf51ee0739a8bf3e74bac285a742757b8a32f4"),
]
def checked(p):
    st=p.lstat()
    if not stat.S_ISREG(st.st_mode) or p.parent.is_symlink() or p.parent.parent.is_symlink():
        raise ValueError(f"unrecognized archive path: {p}")
    return st
def digest(p, opener):
    with opener(p,"rb") as f:return hashlib.file_digest(f,"sha256").hexdigest()
def identity(s):return (s.st_dev,s.st_ino,s.st_size,s.st_mtime_ns,s.st_uid,s.st_gid,s.st_mode)
def main():
    changes=[]
    verified_all=[]
    with open("closed-artifact-archive-only.lock","a") as lock:
        fcntl.flock(lock,fcntl.LOCK_EX)
        for stages, name, receipt, compressed, decoded in GROUPS:
            paths=[Path(s)/"tmp"/name for s in stages]
            original=paths[0]
            known=[]
            for s,p in zip(stages,paths,strict=True):
                if Path(s,"run.exit").read_text().strip()!="0" or Path(s,receipt).read_text().split()[0]!=decoded:
                    raise ValueError(f"not a known completed artifact: {p}")
                st=checked(p)
                if digest(p,open)!=compressed or digest(p,gzip.open)!=decoded:
                    raise ValueError(f"exact archive check failed: {p}")
                known.append((p,st))
            base=known[0][1]
            verified_all.extend(str(p) for p,_ in known)
            for p,st in known[1:]:
                if identity(checked(p))!=identity(st) or identity(checked(original))!=identity(base):
                    raise ValueError(f"file changed since proof: {p}")
                if (st.st_dev,st.st_ino)==(base.st_dev,base.st_ino):continue
                if st.st_dev!=base.st_dev or (st.st_uid,st.st_gid,st.st_mode)!=(base.st_uid,base.st_gid,base.st_mode):
                    raise ValueError(f"archive metadata differs: {p}")
                tmp=p.with_name("."+p.name+".checked-share")
                os.link(original,tmp,follow_symlinks=False)
                try:
                    if identity(checked(tmp))!=identity(base):
                        raise ValueError(f"temporary hardlink is incorrect: {tmp}")
                    os.replace(tmp,p)
                    d=os.open(p.parent,os.O_RDONLY|os.O_DIRECTORY)
                    try:os.fsync(d)
                    finally:os.close(d)
                    if identity(checked(p))!=identity(base) or digest(p,open)!=compressed:
                        raise ValueError(f"published archive does not match: {p}")
                finally:
                    tmp.unlink(missing_ok=True)
                changes.append({"archive":str(p),"shared_from":str(original),
                                "compressed_sha256":compressed,"decoded_sha256":decoded,
                                "allocated_bytes_released":st.st_blocks*512 if st.st_nlink==1 else 0})
    print(json.dumps({"verified":verified_all,"changes":changes,
          "allocated_bytes_released":sum(c["allocated_bytes_released"] for c in changes)},indent=2))
if __name__=="__main__":main()
