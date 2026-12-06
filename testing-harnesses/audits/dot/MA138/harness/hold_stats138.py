from collections import defaultdict
from statistics import median
from pathlib import Path
import sys
d=defaultdict(list)
for l in Path(sys.argv[1]).read_text().splitlines():
    if l.startswith("HOLD138\t"):
        _,shape,mode,*values=l.split("\t")
        d[shape,mode].append([int(v) for v in values])
print("shape mode n wall_p50_ms wall_ratio_min wall_ratio_p50 wall_ratio_max p50_job_ratio p95_job_ratio heap_p50_MB")
for (shape,mode),ds in sorted(d.items()):
    pairs=list(zip(ds,d[shape,"legacy"]))
    if not pairs:continue
    ratio=lambda col:[a[col]/b[col] for a,b in pairs]
    w=ratio(1)
    print(shape,mode,len(ds),round(median(a[1] for a in ds)/1000,3),
          *[round(f(w),3) for f in (min,median,max)],
          round(median(ratio(2)),3),round(median(ratio(3)),3),
          round(median(a[4] for a in ds)/1e6,3))
