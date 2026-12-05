"""Replay measured native index demand and compute a retained-byte upper bound."""
from collections import Counter, OrderedDict, defaultdict
from dataclasses import dataclass
from pathlib import Path
import argparse
import csv
import math
import re
import statistics
import sys
import numpy as np
from scipy.optimize import linprog
from scipy.sparse import coo_matrix

MIB=1<<20
@dataclass
class Native:
    access:list
    sizes:dict
    costs:dict
    first:dict
    counts:Counter
    build_ns:int
    native_peak:int
    observed_outcomes:list
    observed_victims:list

def ingest(path):
    resident=OrderedDict()
    pending=set()
    measured=defaultdict(list)
    sizes={}
    request=[]
    outcomes=[]
    victims=[]
    base_sizes={}
    cnt=Counter()
    used=peak=0
    with open(path) as f:
        for r in csv.DictReader(f,delimiter="\t"):
            e,key,lane,state=r["event"],int(r["id"]),r["phase"],r["state"]
            size,ns,now,cap=(int(r[k]) for k in ("bytes","build_ns","retained_bytes","budget"))
            assert cap==48*MIB,cap
            cnt[(e,state,lane)] += 1
            if e=="A":
                assert state==("hit" if key in resident else "join" if key in pending else "miss"),(r,used)
                request.append((key,lane))
                outcomes.append(state=='hit')
                base_sizes.setdefault(key,size)
                assert base_sizes[key]==size,(key,base_sizes[key],size)
                if state=="hit":
                    resident.move_to_end(key)
                elif state=="miss":
                    pending.add(key)
            elif e=="D":
                old,cost=resident.popitem(last=False)
                assert old==key and cost==size,(r,old,cost)
                used-=size
                victims.append(key)
            elif e=="B":
                assert key in pending,(r,used)
                pending.remove(key)
                assert state in ("retained","oversize"),r
                sizes.setdefault(key,size)
                assert sizes[key]==size and ns>0 and size>=base_sizes[key],r
                measured[key].append(ns)
                if state=="retained":
                    assert size<=cap and key not in resident,r
                    resident[key]=size
                    used+=size
                else:
                    assert size>cap,r
            else:
                raise AssertionError(r)
            assert now==used and 0<=used<=cap,(r,used)
            peak=max(peak,used)
    assert not pending and set(sizes)==set(k for k,_ in request),path
    return Native(request,sizes,{k:int(statistics.median(v)) for k,v in measured.items()},
                  {k:v[0] for k,v in measured.items()},cnt,sum(sum(v) for v in measured.values()),peak,outcomes,victims)

class Sim:
    def __init__(self, policy, sizes, first, cap):
        self.policy,self.sizes,self.first,self.cap=policy,sizes,first,cap
        self.q=OrderedDict()
        self.ghost=OrderedDict()
        self.priority={}
        self.refs={}
        self.seen={}
        self.total_distinct_bytes=0
        self.used=self.peak=self.evicts=0
        self.clock=0.0
        self.hand=None
        self.victims=[]

    def charge(self):
        # Reserve generous per-key research metadata for policies beyond stock.
        if self.policy in ("sieve-mean","sieve-dual"):
            return len(self.seen)*64 + len(self.q)*16
        if self.policy=="two-touch":
            return len(self.ghost)*64
        if self.policy in ("gds","gdsf"):
            return len(self.q)*32
        return 0

    def tokens(self,key):
        s=self.sizes[key]
        if self.policy=="sieve":
            return 1
        mean=self.total_distinct_bytes/max(1,len(self.seen))
        return 2 if s<mean else (0 if self.policy=="sieve-dual" and s>=2*mean else 1)

    def pop(self,k=None):
        if k is None:k=next(iter(self.q))
        self.q.pop(k)
        self.used-=self.sizes[k]
        self.refs.pop(k,None)
        self.priority.pop(k,None)
        self.evicts+=1
        self.victims.append(k)

    def victim(self,request):
        p=self.policy
        if p=="lru-atleast":
            return next((k for k in self.q if self.sizes[k]>=self.sizes[request]),next(iter(self.q)))
        if p in ("gds","gdsf"):
            k=min(self.q,key=self.priority.__getitem__)
            self.clock=self.priority[k]
            return k
        if p.startswith("sieve"):
            # The insertion list stays fixed. A separate clock hand resumes
            # where the preceding scan ended; a hit never reorders the list.
            ring=list(self.q)
            i=ring.index(self.hand) if self.hand in self.q else 0
            while self.q[ring[i]]>0:
                self.q[ring[i]]-=1
                i=(i+1)%len(ring)
            self.hand=ring[i+1] if i+1<len(ring) else None
            return ring[i]
        return next(iter(self.q))

    def update_priority(self,k,hit):
        # The first observed recomputation cost is causal: every cold policy misses on first touch.
        # Do not use later trace observations for an eviction decision.
        self.refs[k]=(self.refs.get(k,0)+1) if hit else 1
        freq=self.refs[k] if self.policy=="gdsf" else 1
        self.priority[k]=self.clock+freq*self.first[k]/self.sizes[k]

    def access(self,key,lane):
        p=self.policy
        size=self.sizes[key]
        hit=key in self.q
        if p in ("sieve-dual","sieve-mean") and key not in self.seen:
            self.seen[key]=size
            self.total_distinct_bytes+=size
        if hit:
            if p.startswith("sieve"):
                self.q[key]=self.tokens(key)
            elif p in ("gds","gdsf"):
                self.update_priority(key,True)
            elif p!="fifo":
                self.q.move_to_end(key)
        else:
            admit=True
            if p=="two-touch":
                admit=key in self.ghost
                self.ghost[key]=None
                self.ghost.move_to_end(key)
                if len(self.ghost)>256:self.ghost.popitem(last=False)
            overhead=32 if p in ("gds","gdsf") else 16 if p in ("sieve-mean","sieve-dual") else 0
            if p=="phase-probation" and lane=="base-warm":
                # A base-major pre-verify scan gets LRU credit only if it does not displace a hot entry.
                admit=self.used+size+self.charge()<=self.cap
            if admit and size+self.charge()+overhead<=self.cap:
                # For SIEVE variants, insert at the newest end without moving the hand.
                while self.q and self.used+size+self.charge()+overhead>self.cap:
                    self.pop(self.victim(key))
                if self.used+size+self.charge()+overhead<=self.cap:
                    self.q[key]=max(0,self.tokens(key)-1) if p.startswith("sieve") else 0
                    self.used+=size
                    if p in ("gds","gdsf"):
                        self.update_priority(key,False)
        while self.q and self.used+self.charge()>self.cap:
            self.pop(self.victim(key))
        self.peak=max(self.peak,self.used+self.charge())
        if self.peak>self.cap:
            raise AssertionError((p,self.peak,self.cap))
        return hit

def sim(native,cap,p):
    s=Sim(p,native.sizes,native.first,cap)
    hits=[]
    for k,lane in native.access:
        hits.append(s.access(k,lane))
    return dict(misses=hits.count(False),
                cost=sum(native.costs[k] for (k,_),h in zip(native.access,hits) if not h),
                bytes=sum(native.sizes[k] for (k,_),h in zip(native.access,hits) if not h),
                evictions=s.evicts,peak=s.peak,victims=s.victims,hits=hits)

def intervals(access,sizes,benefit,cap):
    prev={}
    spans=[]
    for j,k in enumerate(access):
        if k in prev and sizes[k]<=cap:
            spans.append((prev[k],j,sizes[k],benefit[k]))
        prev[k]=j
    return spans

def upper(access,sizes,benefit,cap):
    # Optional bypass: current build scratch is not charged to this retained-byte budget.
    # Between-index positions have 0..B retained bytes; conservation is sparse.
    n=len(access)
    spans=intervals(access,sizes,benefit,cap)
    if not spans:return 0.0,0.0,0
    row=[];col=[];val=[]
    for t in range(n):
        row.append(t);col.append(t);val.append(1.0)
        if t:
            row.append(t);col.append(t-1);val.append(-1.0)
    for k,(l,r,b,w) in enumerate(spans,n):
        row.extend((l,r));col.extend((k,k));val.extend((-b/cap,b/cap))
    matrix=coo_matrix((val,(row,col)),shape=(n,n+len(spans))).tocsr()
    scale=max(x[3] for x in spans)
    objective=np.r_[np.zeros(n),[-w/scale for _,_,_,w in spans]]
    sol=linprog(objective,A_eq=matrix,b_eq=np.zeros(n),bounds=(0,1),method="highs")
    if not sol.success:
        raise RuntimeError(sol.message)
    z=sol.x[n:]
    mixed=int(np.sum((z>1e-6)&(z<1-1e-6)))
    # Round down only at a safe tolerance and verify integral occupancy independently.
    delta=[0]*(n+1)
    feasible=0
    for (l,r,b,w),x in zip(spans,z):
        if x>=1-1e-8:
            delta[l]+=b;delta[r]-=b
            feasible+=w
    inuse=0
    for b in delta:
        inuse+=b
        assert inuse<=cap,(inuse,cap)
    return -sol.fun*scale,feasible,mixed

def brute(access,sizes,benefit,cap):
    spans=intervals(access,sizes,benefit,cap)
    best=0
    for mask in range(1<<len(spans)):
        load=[0]*len(access)
        weight=0
        for i,(a,b,s,w) in enumerate(spans):
            if (mask>>i)&1:
                weight+=w
                for p in range(a,b):load[p]+=s
        if max(load,default=0)<=cap:best=max(best,weight)
    return best

def check():
    from random import Random
    r=Random(38101)
    for equal in (False,True):
        for _ in range(100):
            a=[r.randrange(4) for i in range(10)]
            s={i:2 if equal else r.randint(1,5) for i in range(4)}
            v={i:r.randint(1,97) for i in range(4)}
            cap=r.randint(1,9)
            val,integer,frac=upper(a,s,v,cap)
            exact=brute(a,s,v,cap)
            assert integer<=exact and exact<=val+1e-6,(a,s,v,cap,val,integer,exact)
            if equal:
                # Uniform objects: solver's retained-byte relaxation may leave a fractional slot
                # only when the byte budget is not an integral multiple of object size.
                slots=cap//2*2
                val,integer,frac=upper(a,s,v,slots)
                assert abs(val-exact)<1e-6,(a,s,v,cap,val,exact)
    print("200 brute-force interval checks; variable-size upper bounds and equal-size exact controls pass",file=sys.stderr)

POLICIES=("lru","fifo","lru-atleast","two-touch","phase-probation","sieve","sieve-mean","sieve-dual","gds","gdsf")
def main():
    p=argparse.ArgumentParser()
    p.add_argument("--test",action="store_true")
    p.add_argument("inputs",nargs="*")
    a=p.parse_args()
    if a.test:check()
    w=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
    w.writerow(["trace","procs","budget_mib","policy","demand","unique","builds","joins","native_hits","eval_misses","eval_cost_ns","eval_bytes","peak","lru_model_cost_ns","relax_cost_upper_saved_ns","floor_feasible_cost_saved_ns","relax_frac_vars","objective"])
    for name in a.inputs:
        n=ingest(name)
        trace=Path(name).stem
        procs=int(re.search(r"-p(\d+)-",trace)[1])
        demand=len(n.access)
        m=sum(x for (ev,st,l),x in n.counts.items() if ev=="A" and st=="miss")
        j=sum(x for (ev,st,l),x in n.counts.items() if ev=="A" and st=="join")
        h=demand-m-j
        if procs!=1:
            # Do not interpret a serialized approximation as actual concurrent prediction.
            w.writerow([trace,procs,48,"observed",demand,len(n.sizes),m,j,h,m,n.build_ns,"",n.native_peak,"","","","","observed"])
            continue
        seq=[k for k,lane in n.access]
        for capm in (16,32,48,80):
            cap=capm*MIB
            base=sim(n,cap,"lru")
            if capm==48:
                assert (base["misses"],base["peak"])==(m,n.native_peak),(trace,base,m,n.native_peak)
                assert base["victims"]==n.observed_victims and base["hits"]==n.observed_outcomes,trace
            val,integer,mixed=upper(seq,n.sizes,n.costs,cap)
            no=sum(n.costs[k] for k in seq)
            assert no-base["cost"]<=val+1e-4
            for pol in POLICIES:
                z=sim(n,cap,pol)
                assert no-z["cost"]<=val+1e-4,(trace,pol,no,z,val)
                w.writerow([trace,procs,capm,pol,demand,len(n.sizes),m,j,h,z["misses"],z["cost"],z["bytes"],z["peak"],base["cost"],round(val),integer,mixed,"recompute_estimate"])
            val,integer,mixed=upper(seq,n.sizes,{k:1 for k in n.sizes},cap)
            w.writerow([trace,procs,capm,"hit-opt-bound",demand,len(n.sizes),m,j,h,round(demand-val,5),"","","","","",integer,mixed,"count_lower_bound"])
if __name__=="__main__":main()
