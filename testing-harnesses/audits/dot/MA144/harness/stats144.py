#!/usr/bin/env python3
from collections import defaultdict
from pathlib import Path
from statistics import median
import sys
d=defaultdict(list)
for arg in sys.argv[1:]:
    label, name=arg.split("=",1)
    for ln in Path(name).read_text().splitlines():
        if not ln.startswith("MA144\t"): continue
        _,codec,width,workers,repeat,n,b,a,wall=ln.split("\t")
        d[codec,int(width),int(workers),label].append((int(b),int(a),int(wall)))
names=list(dict.fromkeys(arg.split("=",1)[0] for arg in sys.argv[1:]))
print("codec width workers variant n med_alloc_B med_allocs med_us min_us max_us vs_incumbent_us".replace(" ","\t"))
for codec,width,w in sorted(set(k[:3] for k in d)):
    inc=median(x[2] for x in d[codec,width,w,names[0]])
    for label in names:
        xs=d[codec,width,w,label]
        if not xs:continue
        b,a,t=zip(*xs)
        print(codec,width,w,label,len(xs),median(b),median(a),median(t),min(t),max(t),round(median(t)/inc,3),sep="\t")
