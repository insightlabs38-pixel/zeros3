#!/usr/bin/env python3
from pathlib import Path
from statistics import median
from collections import defaultdict
import json,re,sys

pat=r"MA2731 lane=(\S+) worker=(\d+) pair=(\d+) arm=(\w+) wall_ns=(\d+) cpu_ns=(\d+) sha256=(\w+)"
g=defaultdict(dict)
for lane,w,i,arm,a,b,h in re.findall(pat,Path(sys.argv[1]).read_text()):
    g[lane,int(w)][int(i),arm]=(int(a),int(b),h)
assert len(g)==6
summary={}
for (lane,w),data in g.items():
    assert len(data)==12 and len({r[2] for r in data.values()})==1
    row={}
    for n,k in enumerate(("elapsed","cpu")):
        a=[data[p,"stock"][n] for p in range(6)]
        b=[data[p,"ring"][n] for p in range(6)]
        ratio=median(y/x for x,y in zip(a,b))
        slower=sum(y>x for x,y in zip(a,b))
        row[k]={"paired_median_ratio":ratio,"slower":slower,
                "fails_gate":slower>=5 and ratio>(1.08 if k=="elapsed" else 1.05)}
    row["exact_report"]=data[0,"stock"][2]
    summary[f"{lane}/{w}"]=row
print(json.dumps(summary,sort_keys=True,indent=2))
