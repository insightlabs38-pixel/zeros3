#!/usr/bin/env python3
import collections
import re
import statistics
import sys

data = collections.defaultdict(dict)
for line in open(sys.argv[1]):
    if line.startswith("# "):
        _, trial, lane = line.split()
    m = re.match(r"BenchmarkMA2Index/(\S+)-4\s+\d+\s+([\d.]+) ns/op\s+(?:[\d.]+ MB/s\s+)?(\d+) B/op\s+(\d+) allocs/op", line)
    if m:
        name, ns, b, a = m.groups()
        data[name][trial, lane] = (float(ns), int(b), int(a))
print("lane\tn\tcontrol_ns_range\tpeek_ns_range\tslab_ns_range\tslab_ratio_median_range\tpeek_ratio_median_range\tmedian_bytes_C/P/S\tmedian_allocs_C/P/S")
def stat(vals, places=1):
    return "/".join(f"{x:.{places}f}" for x in (statistics.median(vals), min(vals), max(vals)))
for name, vals in data.items():
    reps = sorted({t for t, _ in vals}, key=int)
    assert len(reps)==7, (name,reps)
    legs = ["control", "ablate", "candidate"]
    rows = [[vals[t,l] for t in reps] for l in legs]
    t = [[p[0] for p in r] for r in rows]
    ratios = [stat([b/a for a,b in zip(t[0],c)], 3) for c in t[:0:-1]]
    am = ["/".join(str(statistics.median([p[i] for p in r])) for r in rows) for i in (1,2)]
    print("\t".join([name,str(len(reps)),*(stat(x) for x in t),*ratios,*am]))
