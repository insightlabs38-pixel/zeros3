#!/usr/bin/env python3
from pathlib import Path
from statistics import median
import json,re
s=Path("raw/compact.log").read_text()
assert "MA3027 complete get=1728 queries=144" in s and "\nPASS\n" in s
p={}
for line in s.splitlines():
    if "MA3027 lane=" not in line: continue
    d=dict(re.findall(r"(\w+)=(\w+)",line))
    k=d.pop("lane"),int(d.pop("pair")),int(d.pop("arm"))
    assert k not in p;p[k]={name:int(v)for name,v in d.items()}
assert len(p)==36
o={}
for lane in ("clustered","interleaved"):
    o[lane]={}
    for arm,name in ((1,"one_slot"),(2,"placebo")):
        m={}
        for k in ("batchcpu","batchwall","getp50","getp95","overlap","queryp95","slots"):
            x,y=([p[lane,i,a][k]for i in range(6)]for a in (0,arm))
            m[k]={"medians":[median(x),median(y)],"lower":sum(v<u for u,v in zip(x,y)),
                  "paired":median(v/u for u,v in zip(x,y)) if min(x)>0 else None}
        o[lane][name]=m
print(json.dumps({"signed_gets":1728,"signed_queries":144,"comparisons":o},indent=2))
