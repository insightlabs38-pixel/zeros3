#!/usr/bin/env python3
"""Exact per-segment repack physical receipts + min-byte compaction model."""
from pathlib import Path
import sys
from dataclasses import dataclass

src=Path(sys.argv[1]).read_text()
tag="\nfor p in sorted(Path(sys.argv[1]).iterdir()):"
assert src.count(tag)==1
g={}
exec(compile(src.split(tag)[0],sys.argv[1],"exec"),g)
alloc,materialize,segments=(g[x] for x in ("alloc","materialize","segments"))

def solve(items,target):
    # Model exact byte costs of rewriting a sealed segment independently.
    # Dropping a wholly dead segment is already accounted for in current.
    current=sum(i[0] for i in items)
    dp={0:(0,0)}
    for old,new,w in items:
        gain=max(0,old-new)
        if not gain:continue
        best=dp.copy()
        for saved,(spent,n) in dp.items():
            k=saved+gain;v=(spent+w,n+1)
            if k not in best or v<best[k]:best[k]=v
        dp=best
    feasible=[(spent,n,-saved) for saved,(spent,n) in dp.items() if current-saved<=target]
    return min(feasible) if feasible else None

for root in sorted(Path(sys.argv[2]).iterdir()):
    stems=set((root/"retained.txt").read_text().splitlines())
    rows=[]
    alive=set()
    for f in sorted((root/"before").iterdir()):
        k=f.name[0].encode()+bytes.fromhex(f.name[1:])
        if f.name in stems:alive.add(k)
        rows.append((k,f.read_bytes(),alloc(f)))
    assert len(alive)==len(stems)
    survivors=[x for x in rows if x[0] in alive]
    native=sum(x[2] for x in survivors)
    for cap in (32768,131072,524288):
      for bykind in (False,True):
        items=[]
        for group in segments(rows,cap,bykind):
            live=[r for r in group if r[0] in alive]
            if not live:continue
            old,*_=materialize(group,cap,bykind,True)
            compact,_,nwrite,_=materialize(live,cap,bykind,True)
            items.append((sum(b for _,b in old),sum(b for _,b in compact),nwrite))
        data,n,fullwrite,di=materialize(survivors,cap,bykind,True)
        global_alloc=sum(x[1] for x in data)
        current=sum(old for old,_,_ in items)
        for percent in (100,75,50):
            target=((native*percent//100)//4096)*4096
            best=solve(items,target)
            info={"result":"infeasible","writes":0,"after":current,"segments":0} if best is None else dict(result="fit",writes=best[0],after=current+best[2],segments=best[1])
            print(f"family={root.name} cap={cap} kind={bykind} percent={percent} native={native} target={target} parked={current} global_after={global_alloc} global_write={fullwrite}",*(f"{k}={v}" for k,v in info.items()))
