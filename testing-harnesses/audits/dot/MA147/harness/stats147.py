#!/usr/bin/env python3
import sys
from pathlib import Path
from statistics import median
from collections import defaultdict
d=defaultdict(list)
for l in Path(sys.argv[1]).read_text().splitlines():
    if not l.startswith("BenchmarkMA147BlockDigest/"):continue
    cols=l.split()
    label=cols[0].split("/",1)[1].rsplit("-",1)[0]
    log,mix,mode=label.split("/")
    def look(u):return float(cols[cols.index(u)-1])
    d[log,mix,mode].append((look("ns/op"),look("B/op"),look("allocs/op")))
print("block_log raw_mixed mode n med_ns allocated_B allocs time_vs_legacy".replace(" ","\t"))
for log,mix,mode in sorted(d):
    t,b,a=map(median,zip(*d[log,mix,mode]))
    inc=median(x[0] for x in d[log,mix,"legacy"])
    print(log,mix,mode,len(d[log,mix,mode]),t,b,a,round(t/inc,3),sep="\t")
