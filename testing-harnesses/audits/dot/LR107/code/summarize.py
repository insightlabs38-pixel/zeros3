#!/usr/bin/env python3
"""Summary of median within-repetition percentiles and pooled 1ms fraction."""
from collections import defaultdict
from pathlib import Path
from statistics import median
import sys

print("panel\tkind\tworkers\tmode\tclass\trole\tn\tp50_ms\tp95_ms\tmax_ms\tfrac_over_1ms")
for path in sys.argv[1:]:
    x = defaultdict(list)
    for line in open(path):
        s = line.split()
        if not s or s[0] != "LR107GAP":
            continue
        _, kind, workers, rep, mode, cls, host, n, med, p95, mx, o100, o1000 = s
        x[kind, int(workers), int(mode), cls, host].append(
            tuple(map(int, [n, med, p95, mx, o1000])))
    for key, v in sorted(x.items()):
        n, med, p95, mx, high = zip(*v)
        role = "leader" if key[-1] == "true" else "follower"
        print(Path(path).stem, *key[:-1], role, sum(n),
              round(median(med)/1e6, 4), round(median(p95)/1e6, 4),
              round(max(mx)/1e6, 4), round(sum(high)/sum(n), 4), sep="\t")
