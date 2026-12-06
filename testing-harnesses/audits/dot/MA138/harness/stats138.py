#!/usr/bin/env python3
from collections import defaultdict
from statistics import median
from pathlib import Path
import sys
d=defaultdict(list)
for l in Path(sys.argv[1]).read_text().splitlines():
    if l.startswith("MATRIX138\t"):
        _,mode,sync,*values=l.split("\t")
        d[sync,mode].append([int(v) for v in values])
print("sync mode n wall_p50_ms wall_ratio_p50 short_p50_ms short_ratio_p50 short_ratio_max short_worst_ratio_p50 heap_p50_MB held_p50")
for (sync,mode),rows in sorted(d.items()):
    refs=d[sync,"legacy"]
    matches=list(zip(rows,refs))
    if not matches:continue
    div=lambda i:[r[i]/max(1,b[i]) for r,b in matches]
    print(sync,mode,len(rows),
          round(median(r[0] for r in rows)/1000,3),round(median(div(0)),3),
          round(median(r[1] for r in rows)/1000,3),round(median(div(1)),3),round(max(div(1)),3),
          round(median(div(2)),3),round(median(r[3] for r in rows)/1e6,3),
          median(r[4] for r in rows))
