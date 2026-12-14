#!/usr/bin/env python3
"""Check the completed native proof and isolate timing from forced-GC samples."""
from pathlib import Path
import re,json
from statistics import median
m={}
p={}
for line in Path("raw/compact.log").read_text().splitlines():
    if not re.search(r'\bMA2956 (?:heap lane=|lane=)',line):continue
    d=dict(re.findall(r'(\w+)=(\w+)',line))
    if "pair" in d:
        k=(d["lane"],int(d["arm"]),int(d["pair"]))
        assert k not in p
        p[k]=d
    else:
        k=(d["lane"],int(d["arm"]))
        assert k not in m
        m[k]=d
timed=Path("raw/compact.log").read_text()
fault=Path("raw/abrupt.log").read_text()
assert "MA2956 complete signed=144" in timed and "\nPASS\n" in timed
assert "MA2956 abrupt complete signed=96" in fault and "\nPASS\n" in fault
assert fault.count("MA2956 exact phase=")==2
res={}
for lane in ("n512","n2048","n4096"):
    base,candidate=[m[(lane,i)] for i in (0,1)]
    for f in ("serialized","samples","syncs"):
        assert base[f]==candidate[f],(lane,f)
    v={}
    for f in ("cpu","wall","alloc","mallocs","syncs"):
        a,b=([int(p[(lane,n,i)][f])for i in range(5)]for n in (0,1))
        if f=="syncs":assert a==b,(lane,a,b)
        v[f]={"paired_median":median(y/x for x,y in zip(a,b)),"better":sum(y<x for x,y in zip(a,b)),"medians":[median(a),median(b)]}
    res[lane]={"heap_delta_bytes":[int(base["delta"]),int(candidate["delta"])],"serialized":int(base["serialized"]),"timed":v}
assert len(p)==30 and len(m)==6
print(json.dumps({"native_signed":144,"abrupt_signed":96,"lanes":res},indent=2))
