"""Summarize repeated decoder-only fixture benchmarks and process CPU."""
import csv
from collections import defaultdict
from pathlib import Path
import re
from statistics import median
import sys

w=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
d=Path(sys.argv[1]); rows=defaultdict(list); cpu=defaultdict(list)
for f in d.glob(("pressure" if "--pressure" in sys.argv else "native")+"-*.log"):
    text=f.read_text().strip()
    if not text.endswith("\nPASS"):continue
    v=f.stem.split("-",2)[2]
    vals=f.with_suffix(".cpu").read_text().split() if f.with_suffix(".cpu").is_file() else []
    if len(vals)==3:cpu[v].append(tuple(map(float,vals)))
    for l in text.splitlines():
        m=re.match(r"(Benchmark\S+)\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op",l)
        if m:
            k,t,b,n=m.groups()
            rows[k,v].append((float(t),int(b),int(n)))
if '--cpu' in sys.argv:
    w.writerow(("variant","samples","median_user_s","median_system_s","median_process_s","all_user_s"))
    for v,rs in sorted(cpu.items()):
        vals=list(map(median,zip(*rs)))
        w.writerow((v,len(rs),*vals,','.join(str(x[0]) for x in rs)))
else:
    w.writerow(("fixture","variant","samples","median_ns","median_B","median_allocs","ns_ratio","B_ratio","allocs_ratio"))
    for (k,v),rs in sorted(rows.items()):
        med=list(map(median,zip(*rs)))
        base=rows.get((k,"base"))
        ratios=[round(n/d,6) if d else "NA" for n,d in zip(med,map(median,zip(*base)))] if base else ["NA"]*3
        w.writerow((k,v,len(rs),*med,*ratios))
