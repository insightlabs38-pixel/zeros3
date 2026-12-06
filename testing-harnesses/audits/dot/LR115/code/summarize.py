#!/usr/bin/env python3
"""Median each measurement lane without combining unlike units."""
from collections import defaultdict
from statistics import median
import sys
from pathlib import Path
for name in sys.argv[1:]:
    d=defaultdict(list)
    for line in Path(name).read_text().splitlines():
        p=line.split()
        if line.startswith("LR115PH "):
            _,phase,rows,_,mode,nanos,size=p
            d["phase",phase,rows,mode].append((int(nanos),int(size)))
        elif line.startswith("LR115COLD "):
            _,delay,_,width,n,sz,nanos=p
            d["cold",delay,width,n].append((int(nanos),int(sz)))
        elif line.startswith("BenchmarkLR115WarmPublication/") and len(p)==8:
            label=p[0].split("/")[-2:] 
            d["full",label[0],label[1]].append((int(p[2]),int(p[4])))
    print(name)
    for k,v in sorted(d.items()):
        print(*k,len(v),*(round(median(z)/1e6,4) for z in zip(*v)),sep="\t")
