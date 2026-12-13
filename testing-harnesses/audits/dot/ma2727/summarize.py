#!/usr/bin/env python3
"""Counterbalanced CLI comparisons; avoid averaging away a worker-specific loss."""
from collections import defaultdict
from pathlib import Path
from statistics import median
import json
import re
import sys

path=Path(sys.argv[1])
data=path.read_text()
block=r"MA2727 lane=(\S+) worker=(\d+) block=(\d+) arm=(\w+) elapsed_ns=(\d+) cpu_ns=(\d+) sha256=(\w+)"
diagnostic=r"MA2727 diagnostic lane=(\S+) worker=(\d+) arm=(\w+) gc_cycles=(\d+) child_rss_kib=(\d+)"
rows=defaultdict(dict)
for lane,w,b,arm,el,cpu,sha in re.findall(block,data):
    rows[lane,int(w)][int(b),arm]=(int(el),int(cpu),sha)
assert len(rows)==6
out={}
for (lane,w),x in rows.items():
    assert len(x)==32 and len({r[2] for r in x.values()})==1,(lane,w)
    group={}
    for arm in ("planner","all","parallel"):
        a={}
        for i,k in enumerate(("elapsed","cpu")):
            before=[x[b,"stock"][i] for b in range(8)]
            after=[x[b,arm][i] for b in range(8)]
            a[k]={"paired_median_ratio":median(n/o for o,n in zip(before,after)),
                  "faster":sum(n<o for o,n in zip(before,after)),
                  "slower":sum(n>o for o,n in zip(before,after))}
        group[arm]=a
    out[lane+"/"+str(w)]={"arms":group,"sha256":x[0,"stock"][2]}
for lane,w,arm,gc,rss in re.findall(diagnostic,data):
    out[lane+"/"+w].setdefault("untimed_diagnostic",{})[arm]={"gc_cycles":int(gc),"child_rss_kib":int(rss)}
print(json.dumps(out,indent=2,sort_keys=True))
