#!/usr/bin/env python3
import sys
from collections import defaultdict
from pathlib import Path
from statistics import median
table=defaultdict(list); hashes=defaultdict(set); modes=[]
for arg in sys.argv[1:]:
    mode,name=arg.split("=",1)
    if mode not in modes:modes.append(mode)
    for l in Path(name).read_text().splitlines():
        if l.startswith("MA146R\t"):
            _,cache,rep,n,gets,read,b,wall,h=l.split("\t")
            hashes["remote",cache].add((n,h))
            table["remote",cache,mode].append((int(gets),int(read),int(b),int(wall)))
        if l.startswith("MA145\t"):
            _,stage,lane,rep,b,a,wall=l.split("\t")
            table[stage,lane,mode].append((0,0,int(b),int(wall)))
        if l.startswith("VERIFY145\t"):
            _,lane,rep,count,b,a,wall,h=l.split("\t")
            hashes["local-full",lane].add((count,h))
            table["local-full",lane,mode].append((0,0,int(b),int(wall)))
        if l.startswith("SHADOW146\t"):
            _,lane,rep,n,gets,read,wall=l.split("\t")
            table["shadow",lane,mode].append((int(gets),int(read),0,int(wall)))
assert all(len(h)==1 for h in hashes.values()),hashes
print("category lane mode samples gets_med bytes_moved_med alloc_med wall_us_med wall_relative min_us max_us".replace(" ","\t"))
for a,b in sorted({k[:2] for k in table}):
    base=median(x[3] for x in table[a,b,modes[0]])
    for mode in modes:
        if not table[a,b,mode]:continue
        g,r,v,w=zip(*table[a,b,mode])
        print(a,b,mode,len(w),median(g),median(r),median(v),median(w),round(median(w)/base,3),min(w),max(w),sep="\t")
