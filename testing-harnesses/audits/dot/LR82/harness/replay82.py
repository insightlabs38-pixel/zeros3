#!/usr/bin/env python3
"""Slot-accounted persistent-cache demand replay; not a model of GET count.
One read event touches a physical page. All grouped lanes reclaim whole
cache files, protect the file being extended, and use the incumbent's
90% trim target. Warm held-out traces do not reset the simulated cache.
"""
import collections
import itertools
from pathlib import Path
import random
import sys

PAGE=16<<10
SLOT=PAGE+8

class Grouped:
    def __init__(self,cap,mode):
        self.cap=cap
        self.mode=mode
        self.groups=collections.OrderedDict()
        self.ghost=collections.OrderedDict()
        self.used=0
        self.evfiles=0
        self.evslots=0
        self.denied=0
        self.writes=0
        self.physical_writes=0
        self.misses=0
        self.miss_bytes=0
        self.ghost_peak=0
        self.streak=0
        self.newgroups=0
        self.peakgroups=0
    def trim(self,keep):
        if self.used+1<=self.cap:return
        target=self.cap*9//10
        while self.used>target:
            oldest=[g for g in itertools.islice(self.groups,9) if g!=keep][:8]
            if not oldest:return
            v=max(oldest,key=lambda g:len(self.groups[g])) if "size" in self.mode else oldest[0]
            count=len(self.groups.pop(v))
            self.evfiles+=1
            self.evslots+=count
            self.used-=count
    def touch(self,file,i,n):
        g=self.groups.get(file)
        if g is not None:
            self.groups.move_to_end(file)
            if i in g:
                assert g[i]==n
                return
        self.misses+=1;self.miss_bytes+=n
        if "admit" in self.mode:
            key=(file,i)
            exists=key in self.ghost
            self.ghost[key]=None
            self.ghost.move_to_end(key)
            while len(self.ghost)>2*self.cap:self.ghost.popitem(last=False)
            self.ghost_peak=max(self.ghost_peak,len(self.ghost))
            if not exists and ("guard" not in self.mode or self.used>=self.cap*3//4):
                if "escape" not in self.mode or self.streak<self.cap:
                    self.streak+=1
                    self.denied+=1
                    return
        self.trim(file)
        if self.used+1>self.cap:
            self.denied+=1
            return
        if file not in self.groups:
            self.newgroups+=1
        g=self.groups.setdefault(file,{})
        self.peakgroups=max(self.peakgroups,len(self.groups))
        g[i]=n
        self.groups.move_to_end(file)
        self.used+=1
        self.writes+=1
        self.streak=0
        self.physical_writes+=n+8
        self.trim(file)
        assert self.used<=self.cap

class PerPage:
    def __init__(self,cap):
        self.cap=cap
        self.pages=collections.OrderedDict()
        self.misses=self.miss_bytes=self.writes=self.physical_writes=0
        self.evfiles=self.evslots=self.denied=self.ghost_peak=self.newgroups=self.peakgroups=0
    def touch(self,file,i,n):
        k=file,i
        if k in self.pages:
            assert self.pages[k]==n
            self.pages.move_to_end(k)
            return
        self.misses+=1;self.miss_bytes+=n
        self.writes+=1;self.physical_writes+=n+8
        self.pages[k]=n
        if len(self.pages)>self.cap:
            self.evslots+=1
            self.pages.popitem(last=False)

def load(path):
    rows=[]
    shape={}
    arc=Path(path)
    for line in arc.read_text().splitlines():
        if not line.startswith("P82\t"):continue
        _,f,i,n=line.split("\t")
        i,n=int(i),int(n)
        assert 0<n<=PAGE and i>=0
        assert shape.setdefault((f,i),n)==n
        rows.append((f,i,n))
    assert rows
    return rows

def synth(shape,seed):
    rng=random.Random(seed)
    for r in range(32):
        if shape=="drift":
            hot=range((r//8)*24,(r//8+1)*24)
        else:hot=range(24)
        for i in range(144):
            h=rng.choice(hot)
            yield "hot"+str(h),rng.randrange(8),PAGE
            if shape in {"scan-once","scan-loop","drift"}:
                tag=r if shape=="scan-once" else (r%3)
                yield "scan"+str(tag),i,PAGE if i!=143 else PAGE//2
            if shape=="large-reused":
                for x in range(3):
                    yield "large"+str(x),i,PAGE

def unit():
    c=Grouped(4,"lru")
    path=[("a",0,4),("b",0,4),("a",1,4),("c",0,4),("b",1,4)]
    for f,i,n in path:c.touch(f,i,n)
    # Occupancy reaches four, then the incumbent evicts the oldest whole file.
    assert c.misses==5 and c.writes==5 and c.used==2 and c.evfiles==2 and c.evslots==3
    a=Grouped(2,"admit")
    for k in range(10):
        a.touch("a",k,10)
    assert a.denied==10 and a.used==0 and a.ghost_peak==4
    for k in (9,9):a.touch("a",k,10)
    assert a.writes==1 and a.misses==11

if __name__=="__main__":
    unit()
    sources=[(Path(s).stem,load(s)) for s in sys.argv[1:]]
    sources.extend((f"{k}-{seed}",list(synth(k,seed))) for seed in (92051,31802) for k in ("scan-once","scan-loop","drift","large-reused"))
    print("trace\trequests\tgroups\tcap_slots\tpolicy\tmisses\tmiss_bytes\twrite_slots\twrite_bytes\tevicted_groups\tevicted_slots\tdenied\tghost_lower_bound_bytes\tmiss_byte_ratio\twrite_ratio\tnew_reclaim_units\tpeak_reclaim_units")
    for title,rs in sources:
        for cap in (32,96,256,768):
            baseline=None
            for mode in ("lru","size","admit","size-admit","admit-guard","size-admit-guard","admit-guard-escape","size-admit-guard-escape","page-lru","seg16","seg64","seg256","seg64-admit-guard"):
                c=PerPage(cap) if mode=="page-lru" else Grouped(cap,mode)
                if mode.startswith("seg"):
                    pages=int(mode.split('-')[0][3:])
                    for f,i,n in rs:c.touch((f,i//pages),i,n)
                else:
                    for f,i,n in rs:c.touch(f,i,n)
                if baseline is None:baseline=c
                if hasattr(c,"groups"):assert sum(map(len,c.groups.values()))==c.used
                print(title,len(rs),len({f for f,_,_ in rs}),cap,mode,c.misses,c.miss_bytes,
                      c.writes,c.physical_writes,c.evfiles,c.evslots,c.denied,16*c.ghost_peak,
                      round(c.miss_bytes/baseline.miss_bytes,4),round(c.physical_writes/baseline.physical_writes,4),c.newgroups,c.peakgroups,sep="\t")
