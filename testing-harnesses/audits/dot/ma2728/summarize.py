#!/usr/bin/env python3
from pathlib import Path
from statistics import median
from collections import defaultdict
import json,re,sys

pat=r"MA2728 arm=(\w+) worker=(\d+) pair=(\d+) wall_ns=(\d+) cpu_ns=(\d+) alloc=(\d+) gc=(\d+) outputs=(\d+) written=(\d+) kept=(\d+) sha256=([0-9a-f]+)"
g=defaultdict(dict)
for arm,w,i,*v in re.findall(pat,Path(sys.argv[1]).read_text()):
    g[int(w)][int(i),arm]=[int(x) for x in v[:-1]]+[v[-1]]
assert len(g)==2
summary={}
for w,data in g.items():
    assert len(data)==12 and len({tuple(x[4:]) for x in data.values()})==1
    row={}
    for n,k in enumerate(("elapsed","cpu","allocated","gc_cycles")):
        a=[data[p,"stock"][n] for p in range(6)]
        b=[data[p,"views"][n] for p in range(6)]
        row[k]={"stock_median":median(a),"views_median":median(b),
                "paired_median_ratio":median(y/x for x,y in zip(a,b)) if min(a)>0 else None,
                "views_lower":sum(y<x for x,y in zip(a,b))}
    row["exact_output"]=data[0,"stock"][4:]
    summary[w]=row
print(json.dumps(summary,sort_keys=True,indent=2))
