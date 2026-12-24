#!/usr/bin/env python3
"""show.py FILE...: medians per (set, pack, disk, trace, phase, arm)"""
import json, statistics as st, sys
from collections import defaultdict
g = defaultdict(list)
for f in sys.argv[1:]:
    for l in open(f):
        d = json.loads(l); g[d["set"], d["pack_kib"], d["disk_kib"], d["rtt"], d["trace"], d["phase"], d["arm"]].append(d)
C = ["n", "gets", "get_mb", "disk_hits", "disk_writes", "disk_corrupt", "io_write_mb", "alloc_peak_mb", "alloc_end_mb", "small_mean", "small_p50", "small_p95", "small_p99", "small_gets", "scan_mean", "scan_gets", "wall_s", "cpu_s", "hwm_kb", "first_ms", "open_ms"]
print("set pack disk rtt trace ph arm".ljust(52), *[c.replace("small_", "s_").replace("disk_", "d_").rjust(10)[:10] for c in C])
for k in sorted(g):
    r = g[k]; v = [len(r)] + [st.median([x.get(c, 0) or 0 for x in r]) for c in C[1:]]
    print(" ".join(map(str, k)).ljust(52), *[(f"{x:.0f}" if x >= 100 else f"{x:.4g}").rjust(10) for x in v])
