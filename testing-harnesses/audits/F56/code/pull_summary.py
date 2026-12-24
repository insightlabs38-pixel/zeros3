#!/usr/bin/env python3
"""pull_summary.py FILE...: medians of the pull lane by store arm and fetch method (cold round 0, warm rounds 1..)."""
import json, statistics, sys
from collections import defaultdict

rows = [json.loads(l) for f in sys.argv[1:] for l in open(f)]
fetch = defaultdict(list)
for r in rows:
    if r["phase"] == "fetch":
        fetch[(r["arm"], r["how"], "cold" if r["round"] == 0 else "warm")].append(r)
print("%-10s %-4s %-5s %6s %9s %9s %9s %9s %9s" % ("store", "how", "pass", "n", "MB wire", "wall s", "srv CPU", "cli CPU", "MB/s"))
for k in sorted(fetch):
    v = fetch[k]
    # sum per pass: one pass = the newest image's layers
    passes = defaultdict(lambda: [0, 0, 0, 0, 0])
    for r in v:
        p = passes[r["round"]]
        p[0] += r["wire"]; p[1] += r["wall_ms"] / 1e3; p[2] += r["server_cpu"]; p[3] += r["client_cpu"]; p[4] += r["gz"]
    med = lambda i: statistics.median(p[i] for p in passes.values())
    print("%-10s %-4s %-5s %6d %9.1f %9.3f %9.2f %9.2f %9.1f" % (k[0], k[1], k[2], len(passes), med(0) / 1e6, med(1), med(2), med(3), med(4) / 1e6 / med(1)))
files = defaultdict(list)
for r in rows:
    if r["phase"] == "file":
        files[r["arm"]].append(r)
for a, v in sorted(files.items()):
    w = sorted(r["wall_ms"] for r in v)
    print("files %-10s n=%d bytes=%.1fMB wall p50=%.2fms p95=%.2fms max=%.1fms total=%.2fs srvCPU=%.2fs" % (
        a, len(v), sum(r["size"] for r in v) / 1e6, w[len(w) // 2], w[int(len(w) * .95)], w[-1], sum(w) / 1e3, sum(r["server_cpu"] for r in v)))
for r in rows:
    if r["phase"] == "index":
        print("index %-10s %-48s entries=%d json=%dKB wall=%.0fms srvCPU=%.2fs" % (r["arm"], r["key"], r["entries"], r["json"] // 1000, r["wall_ms"], r["server_cpu"]))
