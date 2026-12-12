#!/usr/bin/env python3
"""Accounting-only experiment for repeated IDs and offsets in seal indices."""
from pathlib import Path
import argparse, csv, sys
from collections import defaultdict
from hashlib import sha256
import zlib

root=Path(__file__).resolve().parents[1]
sys.path.insert(0,str(root/"lr685"))
from replay import corpus, physical, trace, width

def groups(events,target):
    tail=[]
    off=16
    for key,size in events:
        if tail and off+size>target:
            yield tail,off
            tail,off=[],16
        tail.append((key,off,size))
        off+=size
    # Small active output is identical in every sealed-index variant.
    yield None,off

def varint(x):
    b=bytearray()
    while x>=128:
        b.append((x&127)|128)
        x>>=7
    b.append(x)
    return b

def run(events,target,mode):
    group_count=serial_total=physical_total=0
    for rows,body in groups(events,target):
        if rows is None:
            physical_total+=physical(body)
            break
        group_count+=1
        count=len(rows)
        meta=width(count)
        used={}
        if mode in ("dict","both","adaptive"):
            used=dict.fromkeys(row[0] for row in rows)
            used={k:i for i,k in enumerate(used)}
            meta+=width(len(used))+32*len(used)
        last=16
        new=meta
        stock=width(count)
        payload=varint(count) if mode=="zlib" else None
        for k,off,size in rows:
            if payload is not None:
                payload.append(1)
                payload.extend(k);payload.extend(varint(off));payload.extend(varint(size))
            stock+=33+width(off)+width(size)
            new+=1+(width(used[k]) if used else 32)+width(off-last if mode in ("gap","both","adaptive") else off)+width(size)
            last=off+size
        if payload is not None:
            assert len(payload)==stock
            new=min(1+len(zlib.compress(payload,1)),1+stock)
        if mode=="adaptive":
            # Explicit version/mode byte. Price a stock fallback; no alternate
            # code is selected when it needs more bytes.
            new=min(new+1,stock+1)
        n=body+new+25
        serial_total+=new+25
        physical_total+=physical(n)
    return group_count,serial_total,physical_total

def main():
    a=argparse.ArgumentParser()
    a.add_argument("corpus",type=Path)
    p=a.parse_args().corpus
    w=csv.writer(sys.stdout)
    w.writerow(("family","workload","target","frames","method","sealed_groups","seal_bytes","allocated_group_bytes"))
    for family in ("curl","nginx","zstd"):
        rows=corpus(p,family)
        sizes=dict(rows)
        for h in ("stable","drift","uniform","unique"):
            events=list(trace(rows,h if h!="unique" else "uniform"))
            if h=="unique":
                expanded={}
                rewritten=[]
                for i,(key,frame) in enumerate(events):
                    fresh=sha256(key+i.to_bytes(8,"little")).digest()
                    rewritten.append((fresh,frame))
                    expanded[fresh]=sizes[key]
                tracked_sizes=expanded
                events=rewritten
            else:
                tracked_sizes=sizes
            generations=defaultdict(int)
            short=[]
            for k,n in events:
                generations[k]+=1
                short.append((k,58+width(tracked_sizes[k])+width(generations[k])+1+32+width(tracked_sizes[k])))
            for shape,frames in [("wide",events),("one-piece",short)]:
                for target in (256<<10,1<<20):
                    for mode in ("stock","gap","dict","both","adaptive","zlib"):
                        w.writerow((family,h,target,shape,mode,*run(frames,target,mode)))
if __name__=="__main__":
    main()
