"""Count hits and admission work with equal identity budgets, not modeled latency."""
from collections import OrderedDict, defaultdict
from pathlib import Path
import sys

native=defaultdict(list)
for line in Path(sys.argv[1]).read_text().splitlines():
    if "LR549 row " not in line:
        continue
    a=dict(x.split("=",1) for x in line.split("LR549 row ")[1].split())
    ids=tuple(int(x) for x in a["trace"].split(",") if ":" not in x)
    native[a["lane"]].append((int(a["group"]),ids))
assert set(native)=={"repeat","sweep","interleave"}
assert all(len(v)==32 and all(len(ids)==256 for _,ids in v) for v in native.values())
groups=dict(native["sweep"])
# A deterministic held-out phase shift made by reordering whole observed pages.
# Individual identities within each page and group remain native observation.
phased=[]
for hot in (0,7,12,3):
    for i in range(12):
        g=hot if i%3==0 else (hot+1+i*7)%16
        phased.append((g,groups[g]))
native["phase-shift"]=phased

def touch(m,k,lim):
    had=k in m
    m[k]=None
    m.move_to_end(k)
    if len(m)>lim:
        m.popitem(last=False)
    return had

def model(seq,capacity,policy):
    reglim=min(8,capacity//64) if policy=="region" else 0
    ghostlim=capacity//2 if policy=="ghost" else 0
    limit=capacity-ghostlim-reglim
    reg,ghost,res=OrderedDict(),OrderedDict(),OrderedDict()
    n=hits=inserts=0
    for g,ids in seq:
        seen_group=touch(reg,g,reglim) if reglim else True
        for k in ids:
            n+=1
            if k in res:
                hits+=1
                res.move_to_end(k)
                continue
            if not seen_group:
                continue
            if ghostlim and k not in ghost:
                touch(ghost,k,ghostlim)
                continue
            ghost.pop(k,None)
            touch(res,k,limit)
            inserts+=1
        assert len(res)+len(ghost)+len(reg)<=capacity
    return n,hits,inserts

for lane,seq in sorted(native.items()):
    for cap in (256,512,1024,2048):
        for mode in ("lru","ghost","region"):
            print(lane,cap,mode,*model(seq,cap,mode))
