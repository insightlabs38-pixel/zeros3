#!/usr/bin/env python3
"""Summary of TestDF164LabRead lines: per store and operation, arms side by side (means over operations; tail = p95)."""
import sys, json, collections
R = collections.defaultdict(list)
arms, rows = [], []
for f in sys.argv[1:]:
    for l in open(f):
        if not l.startswith("{"):
            continue
        d = json.loads(l)
        if d["op"] == "rss":
            continue
        a, k = d["arm"], (d["store"], d["rtt"], d["mbit"], d["op"])
        arms.append(a) if a not in arms else 0
        rows.append(k) if k not in rows else 0
        R[k, a].append(d)
m = lambda x, k: sum(d[k] for d in x) / len(x)
def p(x, q):
    v = sorted(d["ms"] for d in x)
    return v[min(len(v) - 1, int(q * len(v)))]
print("| store | link | op | arm | n | GETs | KB | round trips | ms mean | p50 | p95 | first ms | CPU ms | alloc MB |\n|" + "---|" * 14)
for k in rows:
    for a in arms:
        x = R.get((k, a))
        if x:
            print(f"| {k[0]} | {k[1]}/{k[2]:g} | {k[3]} | {a} | {len(x)} | {m(x,'gets'):.1f} | {m(x,'wire')/1e3:.0f} | {m(x,'depth'):.1f} | {m(x,'ms'):.0f} | {p(x,.5):.0f} | {p(x,.95):.0f} | {m(x,'first'):.0f} | {m(x,'cpu'):.0f} | {m(x,'alloc')/1e6:.1f} |")
