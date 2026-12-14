#!/usr/bin/env python3
from pathlib import Path
from statistics import median
import json,re
s=Path("raw/compact.log").read_text()
assert "MA2981 complete signed=144" in s and "\nPASS\n" in s
p={}
for l in s.splitlines():
    if "MA2981 lane=" not in l:continue
    d=dict(re.findall(r"([^\s=]+)=([\w-]+)",l))
    k=(d.pop("lane"),int(d.pop("pair")),int(d.pop("arm")))
    assert k not in p;p[k]={name:int(v) for name,v in d.items()}
assert len(p)==60
o={}
for group,lanes in {"warm":["warm"],"quiet":["quiet1","quiet2","quiet3"],"reclaim":["reclaim"]}.items():
    o[group]={}
    for arm,name in ((1,"prefix"),(2,"placebo")):
        out={}
        for f in ("cpu","wall","alloc","deleted","reclaimed"):
            u,v=([sum(p[l,i,z][f]for l in lanes)for i in range(4)]for z in (0,arm))
            if f in {"deleted","reclaimed"}:assert u==v
            out[f]={"median_values":[median(u),median(v)],"lower":sum(y<x for x,y in zip(u,v)),
                    "paired":median(y/x for x,y in zip(u,v)) if min(u)>0 else None}
        o[group][name]=out
print(json.dumps({"signed":144,"comparisons":o},indent=2))
