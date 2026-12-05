#!/usr/bin/env python3
import collections, pathlib, re, statistics, sys
data = collections.defaultdict(list)
args = sys.argv[1:]
recheck = "--recheck" in args
modes = [a for a in args if a != "--recheck"] or ["base","binary","bound","merge"]
for name in modes:
    for f in pathlib.Path("raw").glob(f"bench-{name}-"+("re*.txt" if recheck else "[123].txt")):
        for line in f.read_text().splitlines():
            g = re.match(r"BenchmarkLR33/([^\s]+)\s+\d+\s+([.\d]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op", line)
            if g:
                k, ns, mem, count = g.groups()
                data[(k, name)].append((float(ns), int(mem), int(count)))
print("case\tmode\tpairs\tmedian_ns\tmin_ns\tmax_ns\tmedian_B\tmedian_allocs")
for k in sorted({k for (k, name) in data}):
    for name in modes:
        v = data[(k,name)]
        if not v:
            continue
        ns,mem,cnt = zip(*v)
        print(k,name,len(v),round(statistics.median(ns),1),min(ns),max(ns),statistics.median(mem),statistics.median(cnt),sep="\t")
