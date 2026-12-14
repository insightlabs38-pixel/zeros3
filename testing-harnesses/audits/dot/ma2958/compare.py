#!/usr/bin/env python3
import re,json
from pathlib import Path
from statistics import median
lines=Path("raw/compact.log").read_text()
assert "MA2958 complete signed=96" in lines and "\nPASS\n" in lines
m={};p={}
for line in lines.splitlines():
    if not re.search(r"\bMA2958 (heap lane=|lane=)",line):continue
    d=dict(re.findall(r"(\w+)=(\w+)",line))
    b,a=int(d["budget"]),int(d["arm"])
    if "pair" in d:
        k=(b,a,int(d["pair"]));assert k not in p;p[k]=d
    else:
        k=(b,a);assert k not in m;m[k]=d
out={}
for b in (64<<20,3<<30):
    a,c=m[b,0],m[b,1]
    for k in ("serialized","samples","syncs"):assert a[k]==c[k],(b,k)
    stats={}
    for k in ("cpu","wall","alloc","mallocs","syncs","gc","pause"):
        x,y=([int(p[b,z,i][k])for i in range(5)]for z in (0,1))
        if k=="syncs":assert x==y
        stats[k]={"medians":[median(x),median(y)],"better":sum(v<u for u,v in zip(x,y)),
                  "paired_median":median(v/u for u,v in zip(x,y)) if min(x)>0 else None}
    out[b]={"heap_delta_bytes":[int(a["delta"]),int(c["delta"])],"serialized":int(a["serialized"]),"timed":stats}
assert len(m)==4 and len(p)==20
print(json.dumps({"signed":96,"metrics":out},indent=2))
