#!/usr/bin/env python3
"""Independent runtime check of descriptor-local readahead, not a pack-engine patch."""
import csv
import hashlib
import os
from pathlib import Path
import random
import sys
import tempfile
import time

root=Path(sys.argv[1])
nbytes=64<<20
data=random.Random(2690).randbytes(nbytes)
fd,path=tempfile.mkstemp(prefix="owned-lr269-",dir=root)
def physical():
    for l in Path("/proc/self/io").read_text().splitlines():
        if l.startswith("read_bytes:"):
            return int(l.split(":")[1])
    raise RuntimeError("read_bytes unavailable")
def run(off,span,policy):
    fd=os.open(path,os.O_RDONLY)
    try:
        # Only the process-owned calibration inode and this descriptor.
        os.posix_fadvise(fd,0,0,os.POSIX_FADV_DONTNEED)
        os.posix_fadvise(fd,0,0,policy)
        before=physical()
        t0=time.monotonic_ns()
        blocks=[os.pread(fd,span,o) for o in off]
        wall=time.monotonic_ns()-t0
        accounted=physical()-before
        assert all(len(b)==span and b==data[i:i+span] for i,b in zip(off,blocks))
        return wall,accounted,hashlib.sha256(b"".join(blocks)).hexdigest()
    finally:
        os.close(fd)
try:
    with os.fdopen(fd,"wb") as f:
        for i in range(0,nbytes,1<<20):
            assert f.write(data[i:i+(1<<20)])==1<<20
        f.flush()
        os.fsync(f.fileno())
    print(f"inode_B\t{nbytes}\tseed\t2690\tsha256\t{hashlib.sha256(data).hexdigest()}",file=sys.stderr)
    w=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
    w.writerow(("pattern","span","trial","advice","requestB","wallNS","physicalB","digest"))
    for name in ("adjacent","staircase","dispersed"):
        for span in (4096,65536):
            for i in range(5):
                if name=="adjacent":
                    hs=list(range(16+i*19,16+i*19+128))
                elif name=="staircase":
                    hs=[16+i+32*j+k for j in range(32) for k in range(4)]
                    # 64KiB staircase also fits 1024 pages.
                    assert max(hs)<nbytes//span
                else:
                    hs=random.Random(2691+i).sample(range(nbytes//span),128)
                offsets=tuple(k*span for k in hs)
                order=("normal","random") if i%2==0 else ("random","normal")
                a={}
                for k in order:
                    policy=os.POSIX_FADV_NORMAL if k=="normal" else os.POSIX_FADV_RANDOM
                    a[k]=run(offsets,span,policy)
                    w.writerow((name,span,i,k,span*len(hs),*a[k]))
                assert a["normal"][2]==a["random"][2]
finally:
    os.remove(path)
