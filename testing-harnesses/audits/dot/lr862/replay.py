#!/usr/bin/env python3
"""Bound fresh shared pack-proof reads; no persistent check cache."""
import json
import random
from dataclasses import dataclass

@dataclass(frozen=True)
class Req:
    pack: int
    gen: int
    size: int
    slot: int
    lo: int
    hi: int

def screen(seed, coverage, turnover, slack):
    rnd=random.Random(seed)
    scrub=[]; verify=[]
    slots=32
    for p in range(384):
        n=rnd.randint(1,28)
        t=p%slots
        scrub.append(Req(p,0,n,t,max(0,t-slack),min(slots-1,t+slack)))
        if rnd.random()<coverage:
            # Existing separate verify pass could be early, late or in-band.
            v=max(0,min(slots-1,t+rnd.randint(-10,10)))
            gen=int(rnd.random()<turnover and v!=t)
            verify.append(Req(p,gen,n,v,v,v))
    used=[0]*slots
    for q in scrub+verify: used[q.slot]+=q.size
    original=sum(used)
    max_baseline=max(used)
    scheduled={q.pack:q.slot for q in scrub}
    index={(q.pack,q.gen):q for q in verify}
    merged=0; shifts=[]
    for q in scrub:
        v=index.get((q.pack,q.gen))
        if not v or not(q.lo<=v.slot<=q.hi):continue
        assert v.size==q.size
        # Existing verify reads at that slot. The scrub consumes the
        # same fresh evidence, not a cached verdict from another tick.
        scheduled[q.pack]=v.slot
        used[q.slot]-=q.size
        merged+=1
        shifts.append(v.slot-q.slot)
    assert all(q.lo<=scheduled[q.pack]<=q.hi for q in scrub)
    assert min(used)>=0 and max(used)<=max_baseline
    assert original-sum(used)==sum(q.size for q in scrub if (v:=index.get((q.pack,q.gen))) is not None and q.lo<=v.slot<=q.hi)
    return original,original-sum(used),merged,max([0,*shifts])

out={}
for name,c,t in [('dense-stable',.88,0),('dense-changing',.88,.40),('sparse-changing',.23,.40)]:
  out[name]={}
  for slack in (0,2,8):
    results=[screen(seed,c,t,slack) for seed in (862,863,864,865,866)]
    stock=sum(x[0] for x in results)
    saved=sum(x[1] for x in results)
    out[name][slack]={'pack_mib_read':stock,'proof_mib_avoided':saved,'avoided_pct':round(100*saved/stock,2),'pairs':sum(x[2] for x in results),'latest_displacement_slots':max(x[3] for x in results)}
print(json.dumps(out,indent=2))
