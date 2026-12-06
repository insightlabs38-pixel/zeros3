#!/usr/bin/env python3
from collections import defaultdict
from pathlib import Path
from statistics import median
import sys
print("panel\tshape\tphase\tmode\tn\tmedian_ms\tmedian_MB\tmedian_allocations")
for path in sys.argv[1:]:
    x=defaultdict(list)
    for line in open(path):
        s=line.split()
        if s and s[0]=="MA171PHASE":
            _,k,p,r,m,t,a,n=s
            x[k,p,int(m)].append((int(t)/1e6,int(a)/1e6,int(n)))
    for key,values in sorted(x.items()):
        print(Path(path).stem,*key,len(values),
              *(round(median(v),4) for v in zip(*values)),sep="\t")
