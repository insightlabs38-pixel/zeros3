from pathlib import Path
from statistics import median
import re,csv,sys
R=Path("raw")
def get(f,p,i):
    s=(R/f"nperf-{f}-{p}-{i}.txt").read_text()
    return dict(re.findall(r"(\w+)=([^\s]+)",next(x for x in s.splitlines() if "MA61NATPERF " in x)))
w=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
w.writerow("family partitions loops pairs stock_ns selected_ns med_ratio min_ratio max_ratio stock_B selected_B stock_allocs selected_allocs graph_selection".split())
for f in ("text-wide","ladder-wide","group-true"):
    s=[get(f,"perf-stock",i) for i in range(1,4)]
    v=[get(f,"perf-selected",i) for i in range(1,4)]
    for a,b in zip(s,v):
        for k in ("sel","bytes","partitions","loops"):
            assert a[k]==b[k],(f,k,a,b)
    med=lambda rows,k:median(int(z[k]) for z in rows)
    r=[int(b["ns"])/int(a["ns"]) for a,b in zip(s,v)]
    w.writerow([f,s[0]["partitions"],s[0]["loops"],len(r),med(s,"ns"),med(v,"ns"),round(median(r),4),round(min(r),4),round(max(r),4),med(s,"alloc"),med(v,"alloc"),med(s,"allocs"),med(v,"allocs"),s[0]["sel"]])
