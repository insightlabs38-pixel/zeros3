#!/usr/bin/env python3
from collections import defaultdict
from pathlib import Path
from statistics import median as M
import sys
print("panel\tlane\tshape\tmode\tpairs\tbaseline_payload\tpriced_payload\tencode_ms\tallocated_MB\ttable_MB")
for path in sys.argv[1:]:
    rows=defaultdict(list)
    for line in open(path):
        s=line.split()
        if s and s[0]=="LR111ANCHOR":
            _,k,p,rep,mode,n,base,wire,ns,alloc,table=s
            rows[k,p,int(mode)].append((int(n),int(base),int(wire),int(ns)/1e6,int(alloc)/1e6,int(table)/1e6))
    for key,v in sorted(rows.items()):
        print(Path(path).stem,*key,*(round(M(c),4) for c in zip(*v)),sep="\t")
