#!/usr/bin/env python3
import json,re
from pathlib import Path
from statistics import median
s=Path("raw/compact.log").read_text()
assert "MA2974 complete exact=6" in s and "\nPASS\n" in s
t={}
for l in s.splitlines():
    if "MA2974 n=" not in l:continue
    d={k:int(v)for k,v in re.findall(r"(\w+)=(-?\d+)",l)}
    k=tuple(d.pop(x)for x in ('n','permille','pair','arm'))
    assert k not in t;t[k]=d
assert len(t)==126
result={}
for n in (20_000,112_000):
 for c in (1,20,200):
    q={}
    for z,name in ((1,"suffix"),(2,"placebo")):
        q[name]={}
        for key in ("heap","build","scan"):
            u,v=([t[n,c,p,a][key] for p in range(7)] for a in (0,z))
            q[name][key]={"baseline":median(u),"candidate":median(v),"paired":median(b/a for a,b in zip(u,v)),"lower":sum(b<a for a,b in zip(u,v))}
    result[f"{n}-{c}"]=q
print(json.dumps(result,indent=2))
