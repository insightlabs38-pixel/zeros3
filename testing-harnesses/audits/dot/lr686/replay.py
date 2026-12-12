#!/usr/bin/env python3
"""In-place-compatible single-stream relocation order sensitivity."""
from pathlib import Path
import argparse, math, statistics, sys

sys.path.insert(0,str(Path(__file__).resolve().parents[1]/"lr685"))
from replay import Segment, corpus, trace

def run(events,target,policy):
    sealed=[]
    active=Segment()
    die={}
    for i in range(len(events)-1,-1,-1):
        key,_=events[i]
        if key in die:
            die[i]=die[key]-i
        die[key]=i
    where={}
    latest={}
    gaps={}
    copies=0
    intervals=[]
    def put(i):
        nonlocal active
        if active.frames and active.data+events[i][1]>target:
            active.sealed=True
            sealed.append(active)
            active=Segment()
        active.put(i,events[i][1])
        where[i]=active
    def occupied():
        return sum(g.physical() for g in sealed)+active.physical()

    for i,(key,n) in enumerate(events):
        if key in latest:
            old=latest[key]
            where[old].live-=events[old][1]
            gaps.setdefault(key,[]).append(i-old)
            gaps[key]=gaps[key][-4:]
        latest[key]=i
        put(i)
        if (i+1)%512 and i+1!=len(events):
            continue
        before=occupied()
        if active.data>64*1024 and 4*active.live<3*(active.data-16):
            active.sealed=True
            sealed.append(active)
            active=Segment()
        victims=[g for g in sealed if 4*g.live<3*(g.data-16)]
        removing={id(g) for g in victims}
        pending=[]
        for g in victims:
            for row in g.frames:
                if latest[events[row][0]]==row:
                    pending.append(row)
                else:
                    assert where.pop(row) is g
        if policy=="size":
            pending.sort(key=lambda j:-events[j][1])
        elif policy=="recent":
            pending.sort(key=lambda j: -(i-j))
        elif policy in ("past","past-reverse"):
            def expected(j):
                k=events[j][0]
                return max(0,statistics.median(gaps[k])-(i-j)) if k in gaps else math.inf
            pending.sort(key=expected,reverse=policy=="past-reverse")
        elif policy=="future":
            pending.sort(key=lambda j: max(0,die[j]-(i-j)) if j in die else math.inf)
        for row in pending:
            put(row)
            copies+=events[row][1]
        peak=max(before,occupied())
        sealed=[g for g in sealed if id(g) not in removing]
        intervals.append((peak,occupied()))
    assert all(g.live>=0 for g in [active]+sealed)
    assert sum(g.live for g in [active]+sealed)==sum(events[i][1] for i in latest.values())
    return copies,max(p for p,a in intervals),intervals[-1][1]

if __name__=="__main__":
    p=argparse.ArgumentParser()
    p.add_argument("corpus",type=Path)
    c=p.parse_args().corpus
    print("family,workload,target,order,copied,peak,final")
    for fam in ("curl","nginx","zstd"):
        rows=corpus(c,fam)
        for shape in ("stable","drift","uniform"):
            events=list(trace(rows,shape))
            for target in (64<<10,256<<10,1<<20):
                for policy in ("stock","size","recent","past","past-reverse","future"):
                    result=run(events,target,policy)
                    print(f"{fam},{shape},{target},{policy},"+",".join(map(str,result)))
