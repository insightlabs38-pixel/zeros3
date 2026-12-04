from collections import defaultdict
from pathlib import Path
from statistics import median
import re
import sys

results=defaultdict(dict)
for file in Path(sys.argv[1]).glob("*.txt"):
    for line in file.read_text().splitlines():
        v=re.match(r'lane=(\w+) pair=(\d+) version=(\w+)',line)
        if v:
            lane,pair,variant=v.groups()
        r=re.match(r'(Benchmark\S+)\s+\d+\s+([\d.]+) ns/op.*?\s+(\d+) B/op\s+(\d+) allocs/op',line)
        if r:
            case,ns,mem,allocs=r.groups()
            results[lane,case,variant][int(pair)]=(float(ns),int(mem),int(allocs))
print("variant\tcase\tbase_ns\tnew_ns\tpaired_pct\tmin_pct\tmax_pct\tbase_B\tnew_B\tbase_allocs\tnew_allocs")
for (lane,case,var),b in sorted(results.items()):
    if var=="base": continue
    a=results[lane,case,"base"]
    assert len(a)==len(b)==5,(lane,case)
    diffs=[100*(b[i][0]/a[i][0]-1) for i in a]
    x,y=[list(map(median,zip(*v.values()))) for v in (a,b)]
    print(f"{lane}\t{case}\t{x[0]:g}\t{y[0]:g}\t{median(diffs):.1f}\t{min(diffs):.1f}\t{max(diffs):.1f}\t{x[1]}\t{y[1]}\t{x[2]}\t{y[2]}")
