#!/usr/bin/env python3
from pathlib import Path
from collections import defaultdict
from statistics import median
import json,re,sys

pat=r'MA2723 PAIR shape=(\S+) mode=(\S+) block=(\d+) n=(\d+) wall_ns=(\d+) cpu_ns=(\d+) allocated=(\d+)'
group=defaultdict(dict)
for shape,mode,i,n,w,c,a in re.findall(pat,Path(sys.argv[1]).read_text()):
    group[shape][mode,int(i)]=tuple(map(int,(n,w,c,a)))
assert len(group)==2
out={}
for shape,rows in group.items():
    assert len(rows)==27
    out[shape]={}
    for mode in ("stock","indices","presized"):
        obj={}
        for j,k in enumerate(("elapsed","cpu","allocated"),start=1):
            a=[rows["stock",i][j]/rows["stock",i][0] for i in range(9)]
            b=[rows[mode,i][j]/rows[mode,i][0] for i in range(9)]
            obj[k]={"stock_median_per_op":median(a),"median_per_op":median(b),
                    "paired_median_ratio":median(y/x for x,y in zip(a,b)),
                    "lower_pairs":sum(y<x for x,y in zip(a,b))}
        out[shape][mode]=obj
print(json.dumps(out,indent=2,sort_keys=True))
