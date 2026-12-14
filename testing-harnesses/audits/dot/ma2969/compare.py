#!/usr/bin/env python3
import json,re
from pathlib import Path
from statistics import median
s=Path("raw/compact.log").read_text()
assert "MA2969 complete signed=144" in s and "\nPASS\n" in s
p={}
for l in s.splitlines():
    if "MA2969 lane=" not in l:continue
    d=dict(re.findall(r"(\w+)=(\w+)",l)); k=(d.pop("lane"),int(d.pop("pair")),int(d.pop("arm")))
    assert k not in p
    p[k]={n:int(v) for n,v in d.items()}
assert len(p)==30
out={}
for lane in ("dense","mixed","legacy"):
    out[lane]={}
    for n in ("cpu","wall","alloc","mallocs"):
        a,b=([p[lane,i,z][n]for i in range(5)]for z in (0,1))
        out[lane][n]={"median_values":[median(a),median(b)],"candidate_lower":sum(y<x for x,y in zip(a,b)),
                      "paired_ratio":median(y/x for x,y in zip(a,b))}
print(json.dumps({"signed":144,"lanes":out},indent=2))
