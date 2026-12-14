#!/usr/bin/env python3
from pathlib import Path
from statistics import median
import json,re
s=Path("raw/compact.log").read_text()
assert "MA2987 complete signed=72" in s and "\nPASS\n" in s
assert "^--- PASS: TestMA2987CandidateOracle" in "^"+s.replace("\n","\n^")
p={}
for l in s.splitlines():
    if "MA2987 n=" not in l:continue
    d={k:int(v)for k,v in re.findall(r"(\w+)=(\d+)",l)}
    key=tuple(d.pop(x)for x in ("n","lane","pair","arm"))
    assert key not in p;p[key]=d
assert len(p)==72
o={}
for n in (12000,20000):
 for lane,label in ((0,"shared"),(1,"wide")):
    group=f"{n}-{label}"
    o[group]={}
    for arm,name in ((1,"ordinal"),(2,"placebo")):
        ps={}
        for k in ("cpu","wall","alloc","mallocs","roots"):
            u,v=([p[n,lane,i,z][k]for i in range(6)]for z in (0,arm))
            if k=="roots":assert u==v
            ps[k]={"medians":[median(u),median(v)],"lower":sum(y<x for x,y in zip(u,v)),
                   "paired":median(y/x for x,y in zip(u,v))}
        o[group][name]=ps
print(json.dumps({"signed":72,"comparisons":o},indent=2))
