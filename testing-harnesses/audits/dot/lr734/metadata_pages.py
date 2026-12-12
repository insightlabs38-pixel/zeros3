#!/usr/bin/env python3
"""Shadow physical-file screen. Does not read or write a ZeroS3 store."""
from hashlib import sha256
import csv, struct, sys

BLOCK=4096
def mint(i):
    return sha256(struct.pack("<Q",i)).digest()+struct.pack("<I",40000+i%48000)
def alloc(b):
    return (len(b)+BLOCK-1)//BLOCK*BLOCK
def split(data, mode):
    if mode in ("fixed1024","fixed256"):
        size=int(mode[5:])
        return [data[i:i+size] for i in range(0,len(data),size)]
    start=0
    out=[]
    for j,row in enumerate(data):
        n=j+1-start
        if n>=1024 or (n>=128 and row[0]==0):
            out.append(data[start:j+1])
            start=j+1
    if start<len(data):out.append(data[start:])
    return out
def receipt(n, pattern, mode):
    base=[mint(i) for i in range(n)]
    versions=[base]
    for r in range(1,16):
        q=versions[-1][:]
        if pattern=="overwrite-local":
            q[n//4]=mint(n*(r+2))
        elif pattern=="insertion-shift":
            i=n//4+r%13
            q.insert(i,mint(n*(r+2)))
            q.pop()
        elif pattern=="distinct-rewrite":
            q=[mint(n*(2+r)+i) for i in range(n)]
        elif pattern!="identical":
            raise AssertionError(pattern)
        versions.append(q)
    objs={}
    archive=[];first=0;peak_leaves=0
    for raw in versions:
        leaves=split(raw,mode)
        ids=[]
        for z in leaves:
            encoded=struct.pack("<4sI",b"ZPTL",len(z))+b"".join(z)
            h=sha256(encoded).digest()
            ids.append(h);objs[h]=encoded
        index=struct.pack("<4sI",b"ZPTI",len(raw))+b"".join(ids)
        root=sha256(index).digest();objs[root]=index;archive.append(root)
        peak_leaves=max(peak_leaves,len(leaves))
        if len(archive)==1:first=sum(map(alloc,objs.values()))
    for root,want in zip(archive,versions):
        idx=objs[root][8:]
        restored=b"".join(objs[idx[i:i+32]][8:] for i in range(0,len(idx),32))
        assert restored==b"".join(want)
    return first,sum(map(alloc,objs.values())),len(objs),peak_leaves
out=csv.writer(sys.stdout,lineterminator="\n")
out.writerow(("rows_per_version","pattern","scheme","first_extent_bytes","all_extent_bytes","unique_files","max_leaves"))
for n in [265,1152,8192]:
    for pattern in ("identical","overwrite-local","insertion-shift","distinct-rewrite"):
        for mode in ("fixed1024","fixed256","anchored128-1024"):
            out.writerow((n,pattern,mode,*receipt(n,pattern,mode)))
