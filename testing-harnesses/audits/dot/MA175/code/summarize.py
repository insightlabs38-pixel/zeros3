#!/usr/bin/env python3
from collections import defaultdict
from pathlib import Path
from statistics import median
import sys
print("panel\tproject\tlayout\tresidual\tmode\tnative_wire\ttransport_wire\tencode_ms\tdecode_ms\talloc_MB")
for path in sys.argv[1:]:
    a=defaultdict(list)
    for line in open(path):
        s=line.split()
        if s and s[0]=="MA175TRANSPORT":
            _,k,l,r,rep,mode,n,w,e,d,m=s
            a[k,l,r,int(mode)].append((int(n),int(w),int(e)/1e6,int(d)/1e6,int(m)/1e6))
    for k,v in sorted(a.items()):
        print(Path(path).stem,*k,*(round(median(c),4) for c in zip(*v)),sep="\t")
