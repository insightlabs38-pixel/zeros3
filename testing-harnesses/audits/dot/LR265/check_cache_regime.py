#!/usr/bin/env python3
"""Calibrate per-file eviction on an owned scratch file; no global cache changes."""
import csv
import hashlib
import os
from pathlib import Path
import random
import sys
import time

TARGET=Path(sys.argv[1])
TOTAL=32*1024*1024
N=128
rng=random.Random(265)
data=rng.randbytes(TOTAL)
p=TARGET/"owned-cache-calibration.bin"

def proc():
    out={}
    for line in Path("/proc/self/io").read_text().splitlines():
        k,v=line.split(":")
        out[k]=int(v)
    return out

def io_pass(fd, ids, n):
    out=[]
    t0=time.monotonic_ns()
    c0=time.process_time_ns()
    for k in ids:
        out.append(os.pread(fd,n,k*n))
    cpu=time.process_time_ns()-c0
    wall=time.monotonic_ns()-t0
    assert [len(b) for b in out]==[n]*len(ids)
    for k,b in zip(ids,out):
        assert b==data[k*n:(k+1)*n],k
    return wall,cpu,hashlib.sha256(b"".join(out)).hexdigest()

print("file_B",TOTAL,"sha256",hashlib.sha256(data).hexdigest(),file=sys.stderr)
fd=os.open(p,os.O_CREAT|os.O_EXCL|os.O_WRONLY,0o600)
try:
    for i in range(0,TOTAL,65536):
        assert os.write(fd,data[i:i+65536])==65536
    os.fsync(fd)
finally:
    os.close(fd)
w=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
w.writerow(("pattern","span","repeat","regime","requested","read_bytes","wall_ns","cpu_ns","bytes_sha256","eviction"))
fd=os.open(p,os.O_RDONLY)
try:
    for n in (4096,65536):
        for pattern in ("sequential","scattered"):
            for trial in range(5):
                if pattern=="sequential":
                    start=17+trial*23
                    ids=list(range(start,start+N))
                else:
                    # Unique pages/blocks prevent repeats from making the cold arm warm.
                    ids=random.Random(2651+trial).sample(range(TOTAL//n),N)
                pair=("candidate-cold","warm") if trial%2==0 else ("warm","candidate-cold")
                for arm in pair:
                    hint="primed"
                    if arm=="warm":
                        io_pass(fd,ids,n)
                    else:
                        try:
                            os.posix_fadvise(fd,0,0,os.POSIX_FADV_DONTNEED)
                            hint="requested"
                        except (AttributeError,OSError) as e:
                            hint=f"unavailable:{type(e).__name__}"
                    prev=proc()
                    wall,cpu,digest=io_pass(fd,ids,n)
                    after=proc()
                    w.writerow((pattern,n,trial,arm,n*len(ids),after["read_bytes"]-prev["read_bytes"],wall,cpu,digest,hint))
finally:
    os.close(fd)
    p.unlink()
