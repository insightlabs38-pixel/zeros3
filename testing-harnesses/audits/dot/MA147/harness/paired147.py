#!/usr/bin/env python3
from collections import defaultdict
from pathlib import Path
from statistics import median
import sys
d=defaultdict(dict)
for arg in sys.argv[1:]:
    mode,name=arg.split("=",1)
    cohort=0
    for line in Path(name).read_text().splitlines():
        cols=line.split("\t")
        if cols[0]=="PAIR":cohort=int(cols[1])
        if cols[0]=="NATIVE147":
            _,w,b,m,i,n,alloc,t=cols
            d[w,b,m,cohort,int(i)][mode]=(int(n),int(alloc),int(t))
print("logical_B block_log raw_mixed pairs trials_per_pass base_alloc_B new_alloc_B paired_wall_med".replace(" ","\t"))
for a,b,c in sorted({k[:3] for k in d}):
    r=[v for k,v in d.items() if k[:3]==(a,b,c)]
    assert all(v.keys()=={"base","selected"} for v in r) and len(r)==36,(a,b,c,len(r))
    assert len({v[k][0] for v in r for k in v})==1
    print(a,b,c,len(r),r[0]["base"][0],median(v["base"][1] for v in r),median(v["selected"][1] for v in r),round(median(v["selected"][2]/v["base"][2] for v in r),3),sep="\t")
