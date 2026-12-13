#!/usr/bin/env python3
from collections import defaultdict
from pathlib import Path
from statistics import median
import json,re,sys

src=Path(sys.argv[1]).read_text()
pat=r"MA2733 lane=(\S+) worker=(\d+) method=(\w+) pair=(\d+) arm=(\w+) wall_ns=(\d+) cpu_ns=(\d+) sha256=(\w+)"
groups=defaultdict(dict)
for lane,w,method,p,a,wall,cpu,h in re.findall(pat,src):
    groups[lane,int(w),method][int(p),a]=(int(wall),int(cpu),h)
assert len(groups)==8
out={}
for (lane,w,method),x in groups.items():
    assert len(x)==16
    assert len({v[2] for v in x.values()})==1
    d={}
    for i,k in enumerate(("elapsed","cpu")):
        ratios=[x[p,"b"][i]/x[p,"a"][i] for p in range(8)]
        d[k]={"median":median(ratios),"min":min(ratios),"max":max(ratios),"b_slower":sum(r>1 for r in ratios)}
    out.setdefault(f"{lane}/{w}",{})[method]=d
for lane,w,t,n in re.findall(r"MA2733 coverage lane=(\S+) worker=(\d+) toggle=(\d) ring_windows=(\d+)",src):
    out[f"{lane}/{w}"].setdefault("untimed_ring_windows",{})[t]=int(n)
print(json.dumps(out,sort_keys=True,indent=2))
