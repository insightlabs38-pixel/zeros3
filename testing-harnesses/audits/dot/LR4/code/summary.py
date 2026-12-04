from collections import defaultdict
from pathlib import Path
from statistics import median
import re
import sys
here=Path(sys.argv[1])
data={}
for line in (here/"panels.log").read_text().splitlines():
    m=re.search(r"PANEL (\w+) cap=(\d+) policy=(\d+) ops=(\d+) opens=(\d+)",line)
    if m:
        case,cap,p,ops,opens=m.groups()
        data[case,int(cap),int(p)]=(int(ops),int(opens))
names=["LRU","SIEVE","FIFO"]
print("serial\tworkload\tcapacity\tpolicy\tqueries\topens\tmiss_pct\tvs_LRU_pp")
for (work,cap,policy),(ops,opens) in sorted(data.items()):
    so,base=data[work,cap,0]
    assert so==ops
    print(f"serial\t{work}\t{cap}\t{names[policy]}\t{ops}\t{opens}\t{100*opens/ops:.3f}\t{100*(opens-base)/ops:+.3f}")
print()
obs=defaultdict(dict)
for line in (here/"parallel.txt").read_text().splitlines():
    if line.startswith("round="):
        round_=int(line[6:])
    m=re.match(r"BenchmarkLR4Cache/(\w+)/policy-(\d+)-\d+\s+\d+\s+([\d.]+) ns/op\s+([\d.]+) opens/op",line)
    if m:
        work,p,ns,o=m.groups()
        obs[work,int(p)][round_]=(float(ns),float(o))
print("parallel\tworkload\tpolicy\tns\topens_per_op\tpaired_time_pct\tpair_min_pct\tpair_max_pct")
for (work,p),x in sorted(obs.items()):
    a=obs[work,0]
    assert len(x)==len(a)==5
    diffs=[100*(x[i][0]/a[i][0]-1) for i in a]
    y=tuple(map(median,zip(*x.values())))
    print(f"parallel\t{work}\t{names[p]}\t{y[0]:g}\t{y[1]:g}\t{median(diffs):.1f}\t{min(diffs):.1f}\t{max(diffs):.1f}")
