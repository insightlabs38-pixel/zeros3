#!/usr/bin/env python3
from collections import defaultdict
from statistics import median
from pathlib import Path
import json
import re
import sys

p=r'MA2718 lane=(\S+) worker=(\d+) pair=(\d+) arm=(\w+) wall_ns=(\d+) cpu_ns=(\d+) maxrss_kib=(\d+) sha256=(\w+)'
d=defaultdict(dict)
for lane,w,n,a,ns,cpu,rss,h in re.findall(p,Path(sys.argv[1]).read_text()):
    d[lane,int(w)][int(n),a]=(int(ns),int(cpu),int(rss),h)
assert len(d)==6
out={}
for (lane,w),rows in d.items():
    assert len(rows)==14 and len({x[3] for x in rows.values()})==1
    out[lane+'/'+str(w)]={}
    for idx,k in enumerate(("elapsed","cpu","rusage_maxrss")):
        a=[rows[i,'before'][idx] for i in range(7)]
        b=[rows[i,'after'][idx] for i in range(7)]
        out[lane+'/'+str(w)][k]={"stock_median":median(a),"next_median":median(b),
            "paired_ratio":median(y/x for x,y in zip(a,b)),
            "pairs_improved":sum(y<x for x,y in zip(a,b))}
print(json.dumps(out,sort_keys=True,indent=2))
