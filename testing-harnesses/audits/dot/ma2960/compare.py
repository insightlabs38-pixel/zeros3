#!/usr/bin/env python3
"""Verify and summarize interleaved retained, direct and 8 MiB-prefix arms."""
import re,json
from pathlib import Path
from statistics import median
s=Path("raw/compact.log").read_text()
assert "MA2960 complete signed=288" in s and "\nPASS\n" in s
heaps={}; timed={}
for line in s.splitlines():
    if "MA2960 lane=" not in line and "MA2960 heap lane=" not in line:continue
    d=dict(re.findall(r"(\w+)=(\w+)",line))
    key=(d.pop("lane"),int(d.pop("budget")),int(d.pop("arm")))
    p=d.pop("pair",None)
    target,key=(heaps,key) if p is None else (timed,(*key,int(p)))
    assert key not in target
    target[key]={k:int(v) for k,v in d.items()}
out={}
for lane in ("n512","n16384"):
    for money in (64<<20,3<<30):
        base=(lane,money)
        ref=heaps[(*base,0)]
        out[f"{lane}-{money}"]={}
        for name,a,c in (("bounded-vs-retained",0,1),("prefix-vs-retained",0,2),("prefix-vs-bounded",1,2)):
            h1,h2=heaps[(*base,a)],heaps[(*base,c)]
            assert all(h1[k]==h2[k]==ref[k] for k in ("serialized","samples","syncs"))
            stats={}
            for k in ("cpu","wall","alloc","mallocs","syncs","gc","pause"):
                x,y=([timed[(*base,z,p)][k]for p in range(5)]for z in (a,c))
                if k=="syncs":assert x==y
                stats[k]={"medians":[median(x),median(y)],"lower":sum(v<u for u,v in zip(x,y)),
                          "ratio":median(v/u for u,v in zip(x,y)) if min(x)>0 else None}
            out[f"{lane}-{money}"][name]={"sampled_heap_delta_bytes":[h1["delta"],h2["delta"]],
                "serialized":ref["serialized"],"timed":stats}
assert len(heaps)==12 and len(timed)==60
print(json.dumps({"signed":288,"lanes":out},indent=2))
