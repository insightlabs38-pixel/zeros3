#!/usr/bin/env python3
"""scale.py SCALE_TSV: per store (keys x versions), median per-pass mark/classify/pass CPU, allocation and graph
bytes of base and new placement passes (the 30 churn passes of each run; two runs per arm)."""
import sys, statistics as st
rows = {}
reopen = {}
for l in open(sys.argv[1]):
    f = l.rstrip("\n").split("\t"); arm = f[0]
    d = dict(kv.split("=", 1) for kv in f[2:] if "=" in kv)
    if f[1] == "DF117SCALE":
        k = (int(d["keys"]), int(d["versions"]))
        rows.setdefault(k, {}).setdefault(arm, []).append(d)
    else:
        reopen.setdefault(arm, []).append(d)
print("keys\tversions\troots\tarm\tscan_ms\tclassify_ms\tclassified\tpass_cpu_ms\talloc_MB\tgraph_KB")
for k in sorted(rows, key=lambda x: (x[0]*x[1], x[0])):
    for arm in ("base3", "new3"):
        v = rows[k].get(arm, [])
        if not v: continue
        med = lambda key, s=1: st.median(float(x[key]) / s for x in v)
        print(f"{k[0]}\t{k[1]}\t{k[0]*k[1]}\t{arm[:-1]}\t{med('scan_ms'):.0f}\t{med('classify_us',1000):.1f}\t{med('classified'):.0f}\t{med('cpu_ms'):.0f}\t{med('alloc',1e6):.1f}\t{med('graph_bytes',1e3):.0f}")
