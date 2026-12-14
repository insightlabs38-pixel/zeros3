#!/usr/bin/env python3
"""Check the completed native proof and isolate timing from forced-GC samples."""
from pathlib import Path
import re,json
from statistics import median
m={}
p={}
for line in Path("raw/compact.log").read_text().splitlines():
    if not re.search(r'\bMA2957 (?:heap lane=|lane=)',line):continue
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

assert "MA2957 complete signed=216" in timed and "\nPASS\n" in timed
res={}
for lane in ("n512","n2048","n4096"):
    base=m[(lane,0)]
    out={}
    for arm in (1,2):
        cand=m[(lane,arm)]
        for f in ("serialized","samples","syncs"):
            assert base[f]==cand[f],(lane,f)
        v={}
        for f in ("cpu","wall","alloc","mallocs","syncs"):
            a,b=([int(p[(lane,n,i)][f])for i in range(5)]for n in (0,arm))
            if f=="syncs":assert a==b,(lane,f,a,b)
            v[f]={"paired_median":median(y/x for x,y in zip(a,b)),"better":sum(y<x for x,y in zip(a,b)),"medians":[median(a),median(b)]}
        out[str(arm)]={"heap_delta_bytes":[int(base["delta"]),int(cand["delta"])],"serialized":int(base["serialized"]),"timed":v}
    res[lane]=out
assert len(p)==45 and len(m)==9
print(json.dumps({"signed":216,"lanes":res},indent=2))
