#!/usr/bin/env python3
"""F21 step 1 arrival set: for each of the five packages, every stable release whose natural base (highest stable
version below it published before it) is not among the two most recently published stable versions before it
(package-level keep-last-2, the F20 lines probe rule). Output TSV: package, version, base, live1, live2, base rank,
publish times of base/live2/version, and the next two later publishes (when the arrival itself would be pruned).
usage: python3 -I arrivals.py TIMES_DIR OUT.tsv"""
import json, os, re, sys
T, OUT = sys.argv[1:3]
PK = ["react", "express", "typescript", "protobufjs", "axios"]
ST = re.compile(r"^(\d+)\.(\d+)\.(\d+)$")
ver = lambda v: tuple(int(x) for x in ST.match(v).groups())
rows = []
for p in PK:
    t = json.load(open(os.path.join(T, p + ".json")))
    order = sorted(t, key=lambda v: t[v])
    for i, v in enumerate(order):
        earlier = order[:i]
        lower = [u for u in earlier if ver(u) < ver(v)]
        if not lower:
            continue
        b = max(lower, key=ver)
        rank = len(earlier) - earlier.index(b)
        if rank <= 2:
            continue
        l1, l2 = earlier[-1], earlier[-2]
        later = order[i + 1:i + 3]
        rows.append((p, v, b, l1, l2, rank, t[b], t[order[order.index(b) + 2]], t[v], later[1] if len(later) > 1 else "", t[later[1]] if len(later) > 1 else ""))
with open(OUT, "w") as f:
    f.write("package\tversion\tbase\tlive1\tlive2\tbase_rank\tt_base\tt_prune\tt_arrival\tpruned_by\tt_arrival_pruned\n")
    for r in rows:
        f.write("\t".join(map(str, r)) + "\n")
print(len(rows), "arrivals")
