#!/usr/bin/env python3
from collections import defaultdict
from pathlib import Path
from statistics import median
import sys

print("panel\tlane\twidth\tmode\tn\telapsed_or_class_p50_ms\tp95_ms\tsync_calls")
for path in sys.argv[1:]:
    x=defaultdict(list)
    for line in open(path):
        s=line.split()
        if not s:
            continue
        if s[0] in ("MA170BATCH","MA170OFFER"):
            _,k,w,r,m,n,total,p50,p95,f,ft,a,at,b=s
            x[k,int(w),int(m)].append((int(total)/1e6,int(p95)/1e6,int(f)))
        elif s[0] in ("MA170CLASS","MA170OCLASS"):
            if s[0]=="MA170CLASS":
                _,k,r,m,c,p50,p95=s
                w="32"
            else:
                _,k,w,r,m,c,p50,p95=s
            x[k+("-part" if c=="0" else "-root"),int(w),int(m)].append(
                (int(p50)/1e6,int(p95)/1e6))
        elif s[0]=="MA170LAG":
            _,k,w,r,m,p95=s
            x[k+"-dispatch",int(w),int(m)].append((0,int(p95)/1e6))
    for k,v in sorted(x.items()):
        print(Path(path).stem,*k,len(v),
              *(round(median(j),4) for j in zip(*v)),sep="\t")
