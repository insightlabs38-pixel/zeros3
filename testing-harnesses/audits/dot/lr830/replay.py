#!/usr/bin/env python3
"""Replay the exact already-delivered DF92 shard inventory (not Go heap or latencies)."""
import bisect
import hashlib
import json
import random
from statistics import median

SHARDS=256
ROT=8
MAP_B=67 # calibrated estimate reported by DF92 at 112k files, not a fixed Go constant

class Slot:
    def __init__(self):
        self.base=[]
        self.dead=bytearray()
        self.plus=set()
    def reset(self, all_files):
        self.base=sorted(all_files)
        self.dead=bytearray((len(self.base)+7)//8)
        self.plus=set()
    def index(self,k):
        i=bisect.bisect_left(self.base,k)
        return i if i<len(self.base) and self.base[i]==k else -1
    def add(self,k):
        i=self.index(k)
        if i<0:
            self.plus.add(k)
        else:
            self.dead[i//8]&=255^(1<<(i%8))
    def drop(self,k):
        self.plus.discard(k)
        i=self.index(k)
        if i>=0:
            self.dead[i//8]|=1<<(i%8)
    def seen(self):
        return self.plus | {k for i,k in enumerate(self.base) if not (self.dead[i//8]>>(i%8)&1)}
    def measure(self):
        return len(self.base),len(self.dead),len(self.plus)

def simulation(n, churn, skew, seed):
    r=random.Random(seed)
    disk=[set()for _ in range(SHARDS)]
    stock=[set()for _ in range(SHARDS)]
    alternative=[Slot()for _ in range(SHARDS)]
    fresh=0
    def next_key():
        nonlocal fresh
        fresh+=1
        h=hashlib.sha256(f"{seed}:{fresh}".encode()).digest()
        b=h[0] if not skew or (fresh%2) else h[0]%16
        return b,h[1:]
    roots=[]
    for _ in range(n):
        q=next_key()
        roots.append(q); disk[q[0]].add(q[1])
    for i in range(SHARDS):
        stock[i]=disk[i].copy(); alternative[i].reset(disk[i])
    ratios=[]; deltas=[]; unresolved=[]; rewrite_counts=[]
    turn=0
    for rep in range(24):
        pend=[]
        for _ in range(round(n*churn)):
            idx=r.randrange(len(roots))
            shard,key=roots[idx]
            disk[shard].discard(key)
            # Independent exact check notices most, but not all, removals.
            if r.randrange(12)!=0:
                stock[shard].discard(key); alternative[shard].drop(key)
            sh,k=next_key()
            roots[idx]=(sh,k); disk[sh].add(k)
            # Out-of-band names are discovered by periodic full shard refresh only.
            if r.randrange(16)!=0: pend.append((sh,k))
            # Test repeated delivery and revivals, not extra logical files.
            if r.randrange(23)==0: pend.append((sh,k))
            if r.randrange(31)==0:
                disk[shard].add(key);pend.append((shard,key))
        for sh,k in pend:
            stock[sh].add(k); alternative[sh].add(k)
        full=rep in (9,19)
        rewrite_counts.append(0)
        slice_id=turn%ROT
        if not full: turn+=1
        for i in range(SHARDS):
            if full or i%ROT==slice_id:
                stock[i]=disk[i].copy();alternative[i].reset(disk[i])
                rewrite_counts[-1]+=len(disk[i])
        missing=0
        for i in range(SHARDS):
            assert stock[i]==alternative[i].seen(),(rep,i)
            missing+=len(disk[i]-stock[i])
        unresolved.append(missing)
        base,bits,delta=map(sum,zip(*(x.measure()for x in alternative)))
        details=31*base+bits+MAP_B*delta+56*SHARDS
        baseline=MAP_B*sum(map(len,stock))
        ratios.append(details/baseline)
        deltas.append(delta)
    return dict(n=n,churn=churn,skew=skew,passes=len(ratios),
                median_model_ratio=median(ratios),worst_model_ratio=max(ratios),
                max_pending_overlay=max(deltas),max_temporarily_untracked=max(unresolved),
                median_listing_rows=median(rewrite_counts),all_exact_to_stock=True)

print(json.dumps([simulation(n,c,s,100+i) for i,(n,c,s) in enumerate([
  (20000,0.001,False),(20000,0.02,False),(20000,0.20,False),
  (112000,0.001,False),(112000,0.02,False),(112000,0.20,False),
  (20000,0.02,True),(20000,0.20,True)])],indent=2))
