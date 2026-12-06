#!/usr/bin/env python3
from collections import defaultdict
from pathlib import Path
from statistics import median
import sys
d=defaultdict(list); exact=defaultdict(set)
labels=[]
for arg in sys.argv[1:]:
    label,name=arg.split("=",1); labels.append(label)
    for ln in Path(name).read_text().splitlines():
        if ln.startswith("MA145\t"):
            _,stage,lane,repeat,b,a,t=ln.split("\t")
            d[stage,lane,label].append((int(b),int(a),int(t)))
        if ln.startswith("VERIFY145\t"):
            _,lane,repeat,count,b,a,t,digest=ln.split("\t")
            assert int(count)>0
            exact[lane].add((int(count),digest))
            d["verify",lane,label].append((int(b),int(a),int(t)))
print("stage lane variant n median_B median_allocs median_us min_us max_us us_vs_base".replace(" ","\t"))
assert len(exact)==2 and all(len(a)==1 for a in exact.values()),exact
for stage,lane in sorted({k[:2] for k in d}):
    base=median(v[2] for v in d[stage,lane,labels[0]])
    for label in labels:
        vals=d[stage,lane,label]
        assert len(vals)>=6,(stage,lane,label,len(vals))
        b,a,t=zip(*vals)
        print(stage,lane,label,len(vals),median(b),median(a),median(t),min(t),max(t),round(median(t)/base,3),sep="\t")
