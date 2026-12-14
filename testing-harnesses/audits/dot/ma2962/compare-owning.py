#!/usr/bin/env python3
import json,re
from pathlib import Path
from statistics import median
s=Path("raw/focus.log").read_text()
assert "MA2962 owning exact three widths" in s and "\nPASS\n" in s
p={}
for line in s.splitlines():
    if "MA2962 owning lane=" not in line:continue
    d=dict(re.findall(r"(\w+)=(\w+)",line))
    k=(int(d.pop("lane")),int(d.pop("pair")),d.pop("arm"))
    assert k not in p
    p[k]={n:int(v)for n,v in d.items()}
assert len(p)==42
o={}
for n in (1,64,512):
    o[n]={}
    for k in ("cpu","wall","alloc","mallocs"):
        q,u=([p[n,i,a][k]for i in range(7)]for a in ("stock","shared"))
        o[n][k]={"stock":median(q),"shared":median(u),
                "paired_ratio":median(b/a for a,b in zip(q,u)),
                "shared_lower":sum(b<a for a,b in zip(q,u))}
print(json.dumps(o,indent=2))
