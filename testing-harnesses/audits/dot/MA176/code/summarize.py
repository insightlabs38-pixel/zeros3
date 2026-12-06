#!/usr/bin/env python3
from collections import defaultdict
from pathlib import Path
from statistics import median
import sys
print("panel\tlayout\tsnapshots\trows\tmode\tmedian_ms\tallocated_MB\tretained_MB")
for path in sys.argv[1:]:
    d=defaultdict(list)
    for l in open(path):
        s=l.split()
        if s and s[0]=="MA176MEM":
            _,k,n,r,rep,mode,t,a,h=s
            d[k,int(n),int(r),int(mode)].append(tuple(map(int,[t,a,h])))
    for k,v in sorted(d.items()):
        print(Path(path).stem,*k,*(round(median(c)/1e6,4) for c in zip(*v)),sep="\t")
