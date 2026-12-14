#!/usr/bin/env python3
import json,re
from pathlib import Path
from statistics import median
s=Path("raw/compact.log").read_text()
assert "MA2964 complete signed=192" in s and "\nPASS\n" in s
p={}
for line in s.splitlines():
    if "MA2964 lane=" not in line:continue
    d=dict(re.findall(r"(\w+)=(\w+)",line)); k=d.pop("lane"),int(d.pop("pair")),int(d.pop("arm"))
    assert k not in p
    p[k]={n:int(v)for n,v in d.items()}
assert len(p)==40
out={}
for n in ("tiny2048","wide4096"):
    out[n]={}
    for a,name in enumerate(("stock","validation","buffer","both")):
        if a==0: continue
        q={}
        for k in ("cpu","wall","alloc","mallocs","syncs","gc","pause"):
            u,v=([p[n,i,z][k]for i in range(5)]for z in (0,a))
            if k=="syncs":assert u==v
            q[k]={"stock":median(u),"candidate":median(v),
                  "paired_ratio":median(b/a for a,b in zip(u,v)) if min(u)>0 else None,
                  "candidate_lower":sum(b<a for a,b in zip(u,v))}
        out[n][name]=q
print(json.dumps({"signed":192,"comparisons":out},indent=2))
