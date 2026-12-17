#!/usr/bin/env python3
"""Medians per (store, cell, arm) of abfinal.tsv rows: usage python3 -I absum.py abfinal.tsv"""
import sys, statistics as S, collections
rows = collections.defaultdict(list)
for l in open(sys.argv[1]):
    f = l.rstrip("\n").split("\t")
    kv = dict(x.split("=", 1) for x in f[5:] if "=" in x)
    rows[(f[0], f[1], f[3])].append(kv)
keys = ["cpu", "bgwall", "gccpu", "gcs", "peaktotal", "p99", "post_miss", "cc_admit", "cc_evict", "written"]
for k in sorted(rows):
    rs = rows[k]
    out = []
    for m in keys:
        v = [float(r[m]) for r in rs if m in r and r[m] not in ("NaN",)]
        if v:
            out.append(f"{m}={S.median(v):.6g}")
    print("\t".join([*k, f"n={len(rs)}", *out]))
