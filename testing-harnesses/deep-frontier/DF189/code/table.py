#!/usr/bin/env python3
"""table.py out.jsonl...: medians by input and phase, new against pin, and the pin's second run against its first."""
import json, sys, collections, statistics as st
V = collections.defaultdict(lambda: collections.defaultdict(list))
D = collections.defaultdict(lambda: collections.defaultdict(set))
for f in sys.argv[1:]:
    for l in open(f):
        if not l.startswith("{"):
            print("!!", l.strip()); continue
        r = json.loads(l)
        if r["m"] == "digest":
            D[r["in"]][r["who"].rstrip("2")].add((r["sha"], r["roots"], r["mans"], r["chunks"])); continue
        for k in ("cpu_ms", "wall_ms", "peak_kb", "heap_kb", "alloc_mb", "graph_kb"):
            if k in r: V[r["in"], r["m"]][k, r["who"]].append(r[k])
print("| input, phase | CPU ms, pin / new | ratio (A/A) | wall ms | ratio (A/A) | peak RSS MB | ratio (A/A) | heap after MB | graph MB |\n|---|---|---|---|---|---|---|---|---|")
for (i, m), v in V.items():
    M = lambda k, w: st.median(v[k, w]) if v[k, w] else 0
    c = []
    for k, d in (("cpu_ms", 1), ("wall_ms", 1), ("peak_kb", 1000)):
        p, n, a = M(k, "pin"), M(k, "new"), M(k, "pin2")
        c.append("%.0f / %.0f | %.2f (%.2f)" % (p / d, n / d, n / p, a / p))
    c.append("%.1f / %.1f" % (M("heap_kb", "pin") / 1000, M("heap_kb", "new") / 1000))
    c.append("%.1f / %.1f" % (M("graph_kb", "pin") / 1000, M("graph_kb", "new") / 1000) if v["graph_kb", "pin"] else "")
    print("| %s, %s | %s |" % (i, m, " | ".join(c)))
for i, w in D.items():
    print("scan digest, %s: %s %s" % (i, "EQUAL" if w["pin"] == w["new"] and len(w["pin"]) == 1 else "DIFFERENT", sorted(w["new"])))
