#!/usr/bin/env python3
import json,re
from pathlib import Path
from statistics import median
s=Path("raw/compact.log").read_text()
assert "MA2972 complete signed=360" in s and "\nPASS\n" in s
p={}
for line in s.splitlines():
    if "MA2972 lane=" not in line:continue
    d=dict(re.findall(r"(\w+)=(\w+)",line)); k=d.pop("lane"),int(d.pop("pair")),int(d.pop("arm"))
    assert k not in p
    p[k]={n:int(v)for n,v in d.items()}
assert len(p)==75
out={}
for n in ("dense","mixed","legacy"):
    out[n]={}
    for a,name in enumerate(("stock","one_lookup","vector","both","placebo")):
        if a==0: continue
        q={}
        for k in ("cpu","wall","alloc","mallocs"):
            u,v=([p[n,i,z][k]for i in range(5)]for z in (0,a))
            q[k]={"stock":median(u),"candidate":median(v),
                  "paired_ratio":median(b/a for a,b in zip(u,v)) if min(u)>0 else None,
                  "candidate_lower":sum(b<a for a,b in zip(u,v))}
        out[n][name]=q
print(json.dumps({"signed":360,"comparisons":out},indent=2))
