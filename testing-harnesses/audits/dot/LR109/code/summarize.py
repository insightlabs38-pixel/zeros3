#!/usr/bin/env python3
from collections import defaultdict
from pathlib import Path
from statistics import median
import sys
print("panel\tlayout\tmode\tphase\tn\tmedian_ms\tmedian_MB\tmedian_allocs")
for path in sys.argv[1:]:
    x=defaultdict(list)
    for line in open(path):
        s=line.split()
        if s and s[0]=="LR109PROOF":
            _,k,p,r,m,t,a,n=s
            x[k,int(m),p].append((int(t)/1e6,int(a)/1e6,int(n)))
    for k,v in sorted(x.items()):
        print(Path(path).stem,*k,len(v),
              *(round(median(z),4) for z in zip(*v)),sep="\t")
