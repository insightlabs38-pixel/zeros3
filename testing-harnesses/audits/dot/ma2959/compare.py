#!/usr/bin/env python3
"""Report paired newer parser vs exact original per writer and fixture."""
import json,re
from pathlib import Path
from statistics import median
s=Path("raw/compact.log").read_text()
assert "MA2959 complete signed=192" in s and "\nPASS\n" in s
timed={}; heap={}
for l in s.splitlines():
    if "MA2959 lane=" not in l and "MA2959 heap lane=" not in l: continue
    d=dict(re.findall(r"(\w+)=(\w+)",l))
    idx=(d.pop("lane"),int(d.pop("arm")))
    p=d.pop("pair",None)
    target,key=(heap,idx) if p is None else (timed,(*idx,int(p)))
    assert key not in target
    target[key]={k:int(v)for k,v in d.items()}
ret={}
for l in ("tiny2048","wide4096"):
    ret[l]={}
    for a,b,g in ((0,1,"retained"),(2,3,"direct_bound")):
        q={}
        for k in ("cpu","wall","alloc","mallocs","syncs"):
            x,y=([timed[l,z,i][k]for i in range(5)]for z in (a,b))
            if k=="syncs":assert x==y
            q[k]={"medians":[median(x),median(y)],"better":sum(v<u for u,v in zip(x,y)),
                "paired_median":median(v/u for u,v in zip(x,y))}
        ret[l][g]={"metrics":q,"heap_delta":[heap[l,a]["delta"],heap[l,b]["delta"]]}
assert len(timed)==40 and len(heap)==8
print(json.dumps({"signed":192,"lanes":ret},indent=2))
