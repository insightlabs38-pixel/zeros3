#!/usr/bin/env python3
"""F17-I002: cheap assignment rules scored on the Track A cost matrix (model totals; the decode-verified evaluator
re-checks any rule written as assign-<tag>.json). skK = each record to its sketch cluster's round-0 COVER dictionary
(no trial encodes); skK+cover = each record keeps the cheaper of that and the pack COVER dictionary (2 trial encodes
per record); kmK = the matrix's codec-space rule (K+1 trial encodes); milp = exact over all candidates.
usage: cheap_rules.py DIR/<family> OUT.jsonl"""
import json, sys
from pathlib import Path
import numpy as np
D = Path(sys.argv[1]); OUT = sys.argv[2]
inst = json.load(open(D / "instance.json"))
n, F = inst["records"], inst["facilities"]; m = len(F)
C = np.fromfile(D / "costs.bin", dtype="<i4").astype(np.int64).reshape(m, n)
O = np.array([f["open"] for f in F], dtype=np.int64)
names = [f["name"] for f in F]; frame = inst["record_framing"] * n
def total(a):
    used = sorted(set(a.tolist())); return int(C[a, np.arange(n)].sum() + O[used].sum() + frame), sum(1 for j in used if O[j] > 0)
cover, none = names.index("cover"), names.index("none")
rows = []
for k in (2, 4, 8, 16):
    p = D / f"assign-sk{k}.json"
    if not p.exists(): continue
    a = np.array(json.load(open(p))["assign"])
    for tag, b in ((f"sk{k}", a), (f"sk{k}+cover", np.where(C[a, np.arange(n)] <= C[cover], a, cover)),
                   (f"sk{k}+cover+none", np.select([C[none] <= np.minimum(C[a, np.arange(n)], C[cover]), C[a, np.arange(n)] <= C[cover]], [none, a], cover))):
        t, nd = total(b); rows.append({"family": inst["family"], "tag": tag, "total_model": t, "dicts": nd, "trial_encodes_per_record": {f"sk{k}": 1, f"sk{k}+cover": 2}.get(tag, 3)})
        json.dump({"assign": b.tolist()}, open(D / f"assign-{tag}.json", "w"))
for r in rows: print(f"{r['family']:8s} {r['tag']:18s} {r['total_model']:>12,d} dicts={r['dicts']}")
with open(OUT, "a") as f:
    for r in rows: f.write(json.dumps(r) + "\n")
