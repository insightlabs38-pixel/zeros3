#!/usr/bin/env python3
from pathlib import Path
from statistics import median
import json,re
s=Path("raw/compact.log").read_text()
assert "MA2992 complete signed=128" in s and "\nPASS\n" in s
assert "--- PASS: TestMA2992CandidateOracle" in s
p={};opened={};choice={}
for line in s.splitlines():
    if "MA2992 lane=" not in line and "MA2992 opens lane=" not in line:continue
    d=dict(re.findall(r"(\w+)=(\w+)",line))
    lane=d.pop("lane")
    arm=int(d.pop("arm"))
    if "pair" in d:
        key=lane,int(d.pop("pair")),arm
        assert key not in p;p[key]={k:int(v)for k,v in d.items()}
    else:
        assert (lane,arm) not in opened;opened[lane,arm]=int(d["count"]);choice[lane,arm]=int(d["choices"])
assert len(p)==128 and len(opened)==16
o={}
for lane in ("clustered","interleaved","partial","sparse"):
    o[lane]={}
    for a,name in enumerate(("stock","strict","relaxed","placebo")):
        d={"opens":[opened[lane,0],opened[lane,a]],"choices":choice[lane,a]}
        for k in ("cpu","wall","alloc","mallocs"):
            u,v=([p[lane,i,z][k]for i in range(8)]for z in (0,a))
            d[k]={"medians":[median(u),median(v)],"lower":sum(y<x for x,y in zip(u,v)),
                  "paired":median(y/x for x,y in zip(u,v))}
        o[lane][name]=d
print(json.dumps({"signed":128,"lanes":o},indent=2))
