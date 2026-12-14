#!/usr/bin/env python3
from pathlib import Path
from statistics import median
import json,re
s=Path("raw/compact.log").read_text()
assert "MA2977 complete exact=576" in s and "--- PASS: TestMA2977NativeInventory" in s
assert "--- PASS: TestMA2977CandidateOracle" in Path("raw/compact.log").read_text()
p={};h={}
for line in s.splitlines():
    if "MA2977 lane=" not in line and "MA2977 heap lane=" not in line:continue
    row=dict(re.findall(r"([^\s=]+)=([\w-]+)",line))
    key=(row.pop("lane"),int(row.pop("pair")),int(row.pop("arm")))
    if "pass" in row:
        k=(*key,int(row.pop("pass")));assert k not in p;p[k]={k:int(v)for k,v in row.items()}
    else:
        assert key not in h;h[key]={k:int(v)for k,v in row.items()}
assert len(p)==512 and len(h)==64
out={}
for lane in ("quiet","reclaim"):
    out[lane]={}
    for b,name in ((1,"converted"),(2,"direct"),(3,"placebo")):
        q={}
        for field in ("cpu","wall","dirs","delta","fullcpu","fullwall"):
            val=[]
            for a in (0,b):
                vals=[]
                for pair in range(8):
                    if field in ("cpu","wall","dirs"):v=sum(p[lane,pair,a,z][field] for z in range(1,9))
                    else:v=h[lane,pair,a][field]
                    vals.append(v)
                val.append(vals)
            u,v=val
            if field=="dirs":assert u==v
            q[field]={"median_values":[median(u),median(v)],"lower":sum(y<x for x,y in zip(u,v)),
                      "paired":median(y/x for x,y in zip(u,v)) if min(u)>0 else None}
        out[lane][name]=q
print(json.dumps({"comparisons":out,"exact_passes":576},indent=2))
