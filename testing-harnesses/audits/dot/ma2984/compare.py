#!/usr/bin/env python3
import json,re
from pathlib import Path
from statistics import median
s=Path("raw/compact.log").read_text()
assert "MA2984 complete signed=48" in s and "\nPASS\n" in s
p={}
for line in s.splitlines():
    if "MA2984 pair=" in line:
        x={k:int(v) for k,v in re.findall(r"(\w+)=(\d+)",line)}
        key=x.pop("pair"),x.pop("arm")
        assert key not in p;p[key]=x
assert len(p)==36
o={}
for arm,name in ((1,"prefix"),(2,"placebo")):
    o[name]={}
    for k in ("cpu","wall","alloc","list_cpu","list_wall","graph_cpu","graph_wall","check_cpu"):
        u,v=([p[i,a][k]for i in range(12)]for a in (0,arm))
        o[name][k]={"medians":[median(u),median(v)],"lower":sum(y<x for x,y in zip(u,v)),
                   "paired":median(y/x for x,y in zip(u,v)) if min(u)>0 else None}
print(json.dumps({"signed":48,"comparisons":o},indent=2))
