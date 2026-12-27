#!/usr/bin/env python3
# summary.py OUT.jsonl : medians per arm, mode and damage of the DF233 lab
import json, sys, statistics as st
from collections import defaultdict
rows = [json.loads(l) for l in open(sys.argv[1])]
g = defaultdict(list)
for r in rows:
    g[(r["Mode"], r["Damage"], r["Arm"])].append(r)
print("%-12s %-10s %-10s %3s %9s %9s %11s %11s %11s %11s %6s %7s %7s %6s %5s" % ("mode", "damage", "arm", "n", "wall ms", "cpu ms", "read B", "write B", "disk W B", "stage B", "rcalls", "rd p99", "rd max", "inode", "exact"))
for k in sorted(g):
    rs = g[k]
    m = lambda f: st.median(r[f] for r in rs)
    g2 = lambda f: st.median(r.get(f, 0) for r in rs)
    print("%-12s %-10s %-10s %3d %9.1f %9.1f %11d %11d %11d %11d %6d %7.1f %7.1f %6s %5s" % (k[0], k[1], k[2], len(rs), m("WallMs"), m("CPUMs"), m("rchar"), m("wchar"),
        m("write_bytes"), m("staging_peak"), g2("syscr"), g2("read_p99_ms"), g2("read_max_ms"), all(r["SameInode"] for r in rs), all(r["Exact"] for r in rs)))
