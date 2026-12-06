#!/usr/bin/env python3
from collections import defaultdict
from pathlib import Path
from statistics import median
import sys

for path in sys.argv[1:]:
    rows=defaultdict(list)
    for line in open(path):
        s=line.split()
        if not s:
            continue
        if s[0]=="LR108PHASE":
            _,shape,kind,rep,ns,alloc,malloc=s
            rows[shape,kind].append(list(map(int,[ns,alloc,malloc])))
        elif s[0]=="LR108INV":
            _,shape,kind,rep,n,uniq,ns,alloc,cap=s
            rows[shape,kind].append(list(map(int,[ns,alloc,cap,n,uniq])))
    for key, group in sorted(rows.items()):
        print(Path(path).stem,*key,len(group),
              *(round(median(col)/(1e6 if i<2 else 1),4)
                for i,col in enumerate(zip(*group))),sep="\t")
