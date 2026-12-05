#!/usr/bin/env python3
"""Summarize Go test benchmarks by observed variant and entire row label."""
import re
import statistics
import sys
from collections import defaultdict
print("receipt\tvariant\tbenchmark\tn\tmedian_ns\tmin_ns\tmax_ns\tmedian_B\tmedian_allocs")
for path in sys.argv[1:]:
    data=defaultdict(list)
    variant="default"
    for line in open(path):
        if line.startswith("variant="):
            variant=line.split()[0][8:]
        if not line.startswith("Benchmark"):
            continue
        match=re.search(r'^(\S+)\s+\d+\s+([\d.]+) ns/op.*?([\d.]+) B/op\s+([\d.]+) allocs/op',line)
        if match:
            name,ns,bs,als=match.groups()
            data[(variant,name)].append((float(ns),float(bs),float(als)))
    for (v,n),rows in sorted(data.items()):
        ns,bs,al=zip(*rows)
        print(path.rsplit("/",1)[-1],v,n,len(rows),statistics.median(ns),min(ns),max(ns),statistics.median(bs),statistics.median(al),sep="\t")
