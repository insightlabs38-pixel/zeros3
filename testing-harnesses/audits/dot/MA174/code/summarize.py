#!/usr/bin/env python3
from collections import defaultdict
from pathlib import Path
from statistics import median
import sys
print("panel\tproject\tlayout\tmode\tbaseline_wire\twire\tmedian_ms\tmedian_MB")
for path in sys.argv[1:]:
    a=defaultdict(list)
    for line in open(path):
        s=line.split()
        if s and s[0]=="MA174ENC":
            _,project,layout,rep,mode,base,wire,ns,alloc=s
            a[project,layout,int(mode)].append((int(base),int(wire),int(ns)/1e6,int(alloc)/1e6))
    for k,v in sorted(a.items()):
        print(Path(path).stem,*k,*(round(median(c),4) for c in zip(*v)),sep="\t")
