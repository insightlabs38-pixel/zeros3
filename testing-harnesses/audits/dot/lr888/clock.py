#!/usr/bin/env python3
"""Deterministic sequential DF96 CLOCK/door feedback model; no elapsed metric."""
from collections import Counter
import hashlib
import json
import random

class Cache:
    def __init__(self, size, mode, scaled):
        self.size, self.mode = size, mode
        self.ring=[]; self.refs={}; self.slot={}; self.hand=0
        slots=64
        while scaled and slots<4*size and slots<4096:slots*=2
        self.door=[None]*slots
        self.k=self.admits=self.sightings=0
        self.hits=self.misses=0
        self.snap_h=self.snap_a=self.snap_l=0
        self.measured=Counter()
    def adapt(self):
        h,a=self.hits-self.snap_h,self.admits-self.snap_a
        self.snap_h,self.snap_a,self.snap_l=self.hits,self.admits,self.hits+self.misses
        if a>=16 and h<2*a:self.k=min(6,self.k+1)
        elif h>=4*a+16:self.k=max(0,self.k-1)
    def access(self, key, bg, fp):
        hit=key in self.slot
        if hit and (not bg or self.mode&2==0):
            self.refs[key]=True
        if not bg or self.mode&1==0:
            self.hits+=hit
            self.misses+=not hit
            if self.hits+self.misses>=self.snap_l+4096:self.adapt()
        self.measured[("bg_" if bg else "fg_")+("hit" if hit else "miss")]+=1
        if hit or bg:return
        door=(fp>>5)%len(self.door)
        if self.door[door]!=fp:
            self.door[door]=fp
            return
        if self.k:
            self.sightings+=1
            if self.sightings&((1<<self.k)-1):return
        if len(self.ring)==self.size:
            while self.refs[self.ring[self.hand%self.size]]:
                self.hand%=self.size
                self.refs[self.ring[self.hand]]=False
                self.hand+=1
            self.hand%=self.size
            old=self.ring[self.hand]
            last=self.ring.pop()
            self.slot.pop(old)
            if self.hand<len(self.ring):
                self.ring[self.hand]=last
                self.slot[last]=self.hand
            del self.refs[old]
        self.slot[key]=len(self.ring)
        self.refs[key]=False
        self.ring.append(key)
        self.admits+=1
        self.measured["admissions"]+=1
        if self.admits>=self.snap_a+32:self.adapt()

def replay(case,n,scaled):
    for mode in range(4):
        c=Cache(n,mode,scaled)
        fps=[int.from_bytes(hashlib.sha256(f"sha-token-{i}".encode()).digest()[8:16],"little")|1 for i in range(4096)]
        rng=random.Random(8121)
        # Warm through ordinary accesses only; actual DF96 door promotion rules apply.
        for k in range(n):
            for _ in range(2):c.access(k,False,fps[k])
        c.measured.clear()
        for cycle in range(1024):
            for j in range(8):
                if case=="shifted":
                    base=0 if cycle<512 else n
                    k=base+int(rng.random()**2*n)
                elif case=="large":
                    k=(cycle*8+j)%(4*n)
                else:
                    k=int(rng.random()**1.6*n)
                c.access(k,False,fps[k])
            for j in range(32):
                if case=="overlap":k=int(rng.random()**1.6*n)
                elif case=="shifted":k=(cycle+j)%(n//2)
                elif case=="large":k=(cycle*7+j)%n
                else:k=(j+cycle)%(n//2)+n
                c.access(k,True,fps[k])
        d=dict(c.measured)
        assert d.get("fg_hit",0)+d.get("fg_miss",0)==8192
        assert d.get("bg_hit",0)+d.get("bg_miss",0)==32768
        print(json.dumps(dict(case=case,capacity_chunks=n,mode=mode,throttle=c.k,door_slots=len(c.door),scaled=scaled,**d),sort_keys=True),flush=True)

for n in (16,64,256):
    for p in ("overlap","shifted","large","disjoint"):
        for scale in (True,False):replay(p,n,scale)
