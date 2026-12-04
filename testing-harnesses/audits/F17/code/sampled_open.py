#!/usr/bin/env python3
"""F17-I002 (post-holdout exploratory): does choosing WHICH dictionaries to open need every record coded with every
candidate? Rule: draw a seeded fraction f of the records, solve greedy + add/drop/swap local search on that sample
(open costs scaled by f, so the open-vs-assign trade-off matches the whole pack), then code every record with each
opened dictionary and keep its cheapest (the "none" context is always available). Model totals from the full cost
matrix written by TestF17Ctx mode matrix. Trial encodes per record = f * candidates (sample) + opened dictionaries.
Limitation: on a normal matrix the candidates were trained on the whole pack. A matrix built with F17_TRAIN_FRAC
(candidates trained on a seeded sample, written as "train" in instance.json) is scored instead by the sample-only
rule "train-sample-open": open on that same sample (overfits: the candidates were trained on it), and by
"train-validate-open": open on a disjoint validation sample of the same size, then code every record with the opened
dictionaries.
usage: sampled_open.py OUT.jsonl DIR/<family> ..."""
import json, sys
from pathlib import Path
import numpy as np

OUT = sys.argv[1]
rows = []
for d in sys.argv[2:]:
    D = Path(d)
    inst = json.load(open(D / "instance.json"))
    n, F = inst["records"], inst["facilities"]; m = len(F)
    C = np.fromfile(D / "costs.bin", dtype="<i4").astype(np.int64).reshape(m, n)
    O = np.array([f["open"] for f in F], dtype=np.int64)
    names = [f["name"] for f in F]; frame = inst["record_framing"] * n
    none = names.index("none")

    def total(S):
        S = sorted(set(S) | {none}); a = np.array(S)[C[S].argmin(axis=0)]
        used = sorted(set(a.tolist()))
        return int(C[a, np.arange(n)].sum() + O[used].sum() + frame), sum(1 for j in used if O[j] > 0)

    def solve(Cs, Os):
        def obj(S): return int(Cs[S].min(axis=0).sum() + Os[S].sum())
        S = [none]; cur = Cs[S].min(axis=0)
        while True:
            g = np.maximum(cur[None, :] - Cs, 0).sum(axis=1) - Os; g[S] = -1
            j = int(g.argmax())
            if g[j] <= 0: break
            S.append(j); cur = np.minimum(cur, Cs[j])
        best, imp = obj(S), True
        while imp:
            imp = False
            for j in range(m):
                if j not in S and obj(S + [j]) < best: S = S + [j]; best = obj(S); imp = True
            for j in list(S):
                if j == none: continue
                T = [x for x in S if x != j]
                if obj(T) < best: S, best, imp = T, obj(T), True
            for j in list(S):
                if j == none: continue
                for k in range(m):
                    if k in S: continue
                    T = [x for x in S if x != j] + [k]
                    if obj(T) < best: S, best, imp = T, obj(T), True; break
        return S

    full, nd = total(solve(C, O.astype(np.float64)))
    tr = inst.get("train")
    rows.append({"family": inst["family"], "rule": "full-matrix", "fraction": 1.0, "seed": 0, "total_model": full,
                 "dicts": nd, "trial_encodes_per_record": m, "candidates": m, "records": n,
                 "candidates_trained_on": len(tr) if tr else n})
    if tr:
        # candidates trained on this sample only (F17_TRAIN_FRAC): open on the same sample, then code every record
        # with the opened dictionaries; the reference rows cover, milp-equivalent (full-matrix) come from this matrix
        idx = np.array(tr)
        S = solve(C[:, idx], O * (len(idx) / n))
        t, nd = total(S)
        cov = int(C[names.index("cover")].sum() + O[names.index("cover")] + frame)
        rows.append({"family": inst["family"], "rule": "train-sample-open", "fraction": round(len(idx) / n, 4), "seed": 0,
                     "sample": int(len(idx)), "total_model": t, "dicts": nd,
                     "trial_encodes_per_record": round(len(idx) / n * m + nd + 1, 2), "candidates": m, "records": n,
                     "vs_full": round(t / full, 4), "cover_sample_trained": cov, "candidates_trained_on": len(tr),
                     "train_seconds": inst.get("train_seconds"), "build_seconds": inst.get("build_seconds")})
        # the in-sample choice overfits (the candidates were trained on those very records): open instead on a disjoint
        # validation sample of the same size drawn from the records the candidates never saw, 5 seeds
        rest = np.setdiff1d(np.arange(n), idx)
        for seed in range(5):
            v = np.random.default_rng(1800 + seed).choice(rest, size=min(len(idx), len(rest)), replace=False)
            S = solve(C[:, v], O * (len(v) / n))
            t, nd = total(S)
            rows.append({"family": inst["family"], "rule": "train-validate-open", "fraction": round(len(v) / n, 4), "seed": seed,
                         "sample": int(len(v)), "total_model": t, "dicts": nd,
                         "trial_encodes_per_record": round(len(v) / n * m + nd + 1, 2), "candidates": m, "records": n,
                         "vs_full": round(t / full, 4), "cover_sample_trained": cov, "candidates_trained_on": len(tr)})
    for f in (() if tr else (0.02, 0.05, 0.1, 0.2)):
        for seed in range(5):
            rng = np.random.default_rng(1700 + seed)
            k = max(8, int(round(f * n)))
            idx = rng.choice(n, size=min(k, n), replace=False)
            S = solve(C[:, idx], O * (len(idx) / n))
            t, nd = total(S)
            rows.append({"family": inst["family"], "rule": "sampled-open", "fraction": f, "seed": seed, "sample": int(len(idx)),
                         "total_model": t, "dicts": nd, "trial_encodes_per_record": round(len(idx) / n * m + nd + 1, 2),
                         "candidates": m, "records": n, "vs_full": round(t / full, 4)})
    for r in rows:
        if r["family"] == inst["family"]:
            print(f"{r['family']:10s} {r['rule']:13s} f={r['fraction']:<5} s={r['seed']} {r['total_model']:>12,d} dicts={r['dicts']:2d} enc/rec={r['trial_encodes_per_record']}")
with open(OUT, "a") as fo:
    for r in rows: fo.write(json.dumps(r) + "\n")
