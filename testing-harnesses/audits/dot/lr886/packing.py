#!/usr/bin/env python3
"""Model one expiry pulse: first-known label vs eventual reference ownership."""
import hashlib as h
import json
import sys
import tarfile
from pathlib import Path

root = Path(sys.argv[1] if len(sys.argv)>1 else ".")
pairs=(
 ("curl","lr735/fixture/curl-8.23.0.tar.gz","lr735/fixture/curl-8.24.0.tar.gz"),
 ("libarchive","lr803/fixture/libarchive-3.8.8.tar.gz","lr803/fixture/libarchive-3.8.9.tar.gz"),
 ("cmake","lr735/fixture/cmake-4.3.5.tar.gz","lr735/fixture/cmake-4.3.6.tar.gz"),
)
pins = {path: digest for digest,path in [line.split() for line in (root/"lr886/inputs.sha256").read_text().splitlines()]}
header, per = 64, 48
def read(rel):
    path=root/rel
    with path.open("rb") as source:
        assert h.file_digest(source,"sha256").hexdigest()==pins[rel]
    with tarfile.open(path,"r|gz") as t:
        out={}
        for m in t:
            if not m.isfile() or "/" not in m.name:
                continue
            k=m.name.split("/",1)[1]
            f=t.extractfile(m); lst=[]
            for piece in iter(lambda:f.read(16384),b""):
                lst.append((h.sha256(piece).digest(),len(piece)))
            out[k]=lst
    return out

def round4k(n):
    return (n+4095)&-4096

def packs(rows,target):
    n=header
    result=[]
    row=[]
    for digest,size,live in rows:
        if row and n+size+per>target:
            result.append((round4k(n),row))
            n=header; row=[]
        row.append((digest,size,live))
        n+=size+per
    if row:
        result.append((round4k(n),row))
    return result

def run(family, old, new, arrival, target, threshold):
    traffic={}
    for v,source in enumerate((old,new)):
        for key,records in source.items():
            if arrival=="old-first":
                order=bytes([v])+key.encode()
            else:
                order=h.sha256(bytes([v])+key.encode()).digest()
            for i,(digest,size) in enumerate(records):
                at=(order,i)
                row=traffic.setdefault(digest,[at,size,v,v==1,v==0])
                assert row[1]==size
                if at<row[0]:
                    row[0],row[2]=at,v
                row[3]|=v==1
                row[4]|=v==0
    base=sorted(traffic,key=lambda x:traffic[x][0])
    canon=sum(r[1] for r in traffic.values())
    keep={d for d,r in traffic.items() if r[3]}
    for arm in ("chronological","first-label","eventual"):
        cls=lambda x:0 if arm=="chronological" else traffic[x][2] if arm=="first-label" else int(x in keep)
        groups={}
        for d in base:
            groups.setdefault(cls(d),[]).append((d,traffic[d][1],d in keep))
        before=[p for rs in groups.values() for p in packs(rs,target)]
        retained, staged, dead_stuck, n_removed = [], [], 0, 0
        for blocks,rs in before:
            live=[r for r in rs if r[2]]
            dead=sum(r[1]+per for r in rs if not r[2])
            body=sum(r[1]+per for r in rs)
            if dead*100>=body*threshold:
                staged.extend(live)
                n_removed+=1
            else:
                retained.append((blocks,rs))
                dead_stuck+=dead
        after=retained+packs(staged,target)
        assert {d for _,rs in after for d,_,live in rs if live}==keep
        assert sum(len(rs) for _,rs in after)==len({d for _,rs in after for d,_,_ in rs})
        print(json.dumps(dict(family=family,arrival=arrival,target=target,threshold=threshold,arm=arm,
           before=sum(n for n,_ in before),after=sum(n for n,_ in after),rewrite=sum(n for n,_ in packs(staged,target)),
           removed=n_removed,dead_stuck=dead_stuck,unique_payload=canon,
           old_and_new_shared=sum(r[1] for r in traffic.values() if r[3] and r[4]),
           late_promoted=sum(r[1] for r in traffic.values() if r[3] and r[2]==0)),sort_keys=True),flush=True)
for family,x,y in pairs:
    if len(sys.argv)>2 and family not in sys.argv[2:]:
        continue
    old,new=read(x),read(y)
    for arrival in ("old-first","mixed"):
        for target in (256<<10,1<<20):
            for threshold in (30,60):
                run(family,old,new,arrival,target,threshold)
