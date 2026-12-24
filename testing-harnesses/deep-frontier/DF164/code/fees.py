#!/usr/bin/env python3
"""Modeled request and transfer price of the counted GETs and bytes, per 1000 operations (US cents); illustrative list prices."""
import sys, json, collections
P = {"same region": (0.0004, 0.0), "internet egress": (0.0004, 0.09), "archive, retrieval": (0.01, 0.03)}  # per 1000 GETs, per GB
T = collections.defaultdict(lambda: [0, 0, 0])
for f in sys.argv[1:]:
    for l in open(f):
        d = json.loads(l)
        if d["op"] == "rss" or d["arm"] == "again" or d["rtt"] != 20:
            continue
        t = T[d["store"], d["op"], d["arm"]]
        t[0] += 1; t[1] += d["gets"]; t[2] += d["wire"]
print("| store | op | " + " | ".join(f"{p}: base, new" for p in P) + " |\n|" + "---|" * (2 + len(P)))
for s, o in dict.fromkeys((k[0], k[1]) for k in T):
    row = []
    for g, b in P.values():
        c = [100 * 1000 * (T[s, o, a][1] / 1000 * g + T[s, o, a][2] / 1e9 * b) / T[s, o, a][0] for a in ("base", "new")]
        row.append(f"{c[0]:.3f}, {c[1]:.3f} ({100*(c[1]/c[0]-1):+.0f}%)")
    print(f"| {s} | {o} | " + " | ".join(row) + " |")
