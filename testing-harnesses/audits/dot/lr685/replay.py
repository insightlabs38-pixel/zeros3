#!/usr/bin/env python3
"""Reclaim policy model using ZeroS3 group/seal framing, not product code."""
from collections import defaultdict
from dataclasses import dataclass, field
from hashlib import sha256
from pathlib import Path
import argparse, math, random, statistics, tarfile

def width(x):
    return max(1,(x.bit_length()+6)//7)

def physical(n):
    return ((n+4095)//4096)*4096

@dataclass
class Segment:
    frames: list = field(default_factory=list)
    data: int = 16
    live: int = 0
    index: int = 0
    sealed: bool = False

    def put(self, row, size):
        self.frames.append(row)
        self.index += 33+width(self.data)+width(size)
        self.data += size
        self.live += size

    def physical(self):
        return physical(self.data+(25+width(len(self.frames))+self.index if self.sealed else 0))

def corpus(path, family):
    p=sorted(path.glob(f"{family}-*.tar.gz"))
    if not p:
        raise ValueError(family)
    candidates={}
    with tarfile.open(p[-1]) as f:
        for m in sorted(f.getmembers(),key=lambda x:x.name):
            if not m.isfile() or not 4*1024<=m.size<=512*1024: continue
            d=sha256(f.extractfile(m).read()).digest()
            candidates.setdefault(d,m.size)
            if len(candidates)>=256: break
    assert len(candidates)>=64
    return sorted(candidates.items())

def trace(rows, shape):
    rng=random.Random(614023)
    idx=list(range(len(rows)))
    generations=defaultdict(int)
    for i in range(12_000):
        if shape=="uniform":
            j=rng.choice(idx)
        else:
            head=0 if shape=="stable" else (i//2400*29)%len(idx)
            n=rng.randrange(100)
            if n<78:
                j=(head+rng.randrange(12))%len(idx)
            elif n<95:
                j=(head+12+rng.randrange(36))%len(idx)
            else:
                j=rng.choice(idx)
        key,size=rows[j]
        generations[key]+=1
        whole,partial=divmod(size,1024)
        pieces=whole+bool(partial)
        frame=58+width(size)+width(generations[key])+width(pieces)+whole*(32+width(1024))
        if partial:
            frame+=32+width(partial)
        yield key,frame

def run(trace, target, policy, streams):
    used=defaultdict(list)
    active={}
    sealed=[]
    latest={}
    gaps=defaultdict(list)
    place={}
    forward={}
    seen={}
    all_gaps=[]
    for i,(key,size) in enumerate(trace):
        if key in seen: forward[seen[key]]=i-seen[key]
        seen[key]=i

    def address(row,stream):
        key,size=trace[row]
        g=active.setdefault(stream,Segment())
        if g.frames and g.data+size>target:
            g.sealed=True
            sealed.append(g)
            active[stream]=g=Segment()
        g.put(row,size)
        place[row]=g

    def gc():
        nonlocal sealed,writes,copied
        for i,g in list(active.items()):
            if g.data>64*1024 and 4*g.live<3*(g.data-16):
                g.sealed=True
                sealed.append(g)
                del active[i]
        victims=[g for g in sealed if 4*g.live<3*(g.data-16)]
        v={id(g) for g in victims}
        sealed=[g for g in sealed if id(g) not in v]
        for g in victims:
            for row in g.frames:
                key,size=trace[row]
                if latest[key]==row:
                    address(row,used[key][-1])
                    copied+=size
                    writes+=1
                else:
                    assert place.pop(row) is g

    seen.clear()
    cuts=[]
    def bucket(value):
        return sum(value>c for c in cuts)
    nd=0; samples=[]; copied=writes=0
    for i,(key,size) in enumerate(trace):
        if i and i%512==0 and policy!="fifo":
            # Use only completed lifetimes at this point to set stream
            # thresholds. The hindsight arm uses these identical cut points.
            q=sorted(all_gaps[-4096:])
            if q:
                cuts=[q[min(len(q)-1,len(q)*k//streams)] for k in range(1,streams)]
        if key in latest:
            old=latest[key]
            seg=place[old]
            seg.live-=trace[old][1]
            gap=i-old
            gaps[key].append(gap); all_gaps.append(gap)
            if len(gaps[key])>4: gaps[key].pop(0)
        guess=math.inf if key not in gaps else statistics.median(gaps[key])
        lane=0 if policy=="fifo" else bucket(forward.get(i,math.inf) if policy=="hindsight" else guess)
        used[key].append(lane)
        address(i,lane)
        latest[key]=i
        if (i+1)%512==0 or i+1==len(trace):
            before=sum(g.physical() for g in list(active.values())+sealed)
            gc()
            after=sum(g.physical() for g in list(active.values())+sealed)
            samples.append((before,after))
            nd=max(nd,len(active))
    assert all(g.live>=0 for g in list(active.values())+sealed)
    assert sum(g.live for g in list(active.values())+sealed)==sum(trace[i][1] for i in latest.values())
    return copied,writes,max(x[0] for x in samples),samples[-1][1], nd

def main():
    a=argparse.ArgumentParser()
    a.add_argument("corpus",type=Path)
    z=a.parse_args()
    print("family,workload,target,policy,streams,user_frame_bytes,copied_frame_bytes,copied_frames,peak_sampled_alloc,final_alloc,peak_open_groups")
    for family in ["curl","nginx","zstd"]:
        rows=corpus(z.corpus,family)
        for shape in ["stable","drift","uniform"]:
            events=list(trace(rows,shape))
            user=sum(k for _,k in events)
            for target in (64<<10,256<<10,1<<20):
                for policy, streams in [("fifo",1),("causal",2),("causal",4),("hindsight",2),("hindsight",4)]:
                    stats=run(events,target,policy,streams)
                    print(f"{family},{shape},{target},{policy},{streams},{user},"+",".join(map(str,stats)))
if __name__=="__main__":
    main()
