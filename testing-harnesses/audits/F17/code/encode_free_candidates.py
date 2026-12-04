#!/usr/bin/env python3
"""F17-I002 (post-holdout exploratory): candidates that cost no trial encode to make. Keep only the candidate
dictionaries a writer can train without coding records: none, engine sampler, COVER, COVER per extension group, and
COVER per sketch cluster before any codec-space round (km<k>.r0.*). Drop the Lloyd-refined ones (km<k>.r1/r2), whose
training codes every record's first 64 KiB with every cluster dictionary. Then: greedy + local search on the full
restricted matrix (within 0.5% of the exact MILP on every instance here), and sampled opening (5% and 10% of
records, 5 seeds) followed by coding every record with the opened dictionaries. Model totals from the matrix.
usage: encode_free_candidates.py OUT.jsonl DIR/<family> ..."""
import json, re, sys
from pathlib import Path
import numpy as np

OUT = sys.argv[1]
rows = []
for d in sys.argv[2:]:
    D = Path(d)
    inst = json.load(open(D / "instance.json"))
    n, F = inst["records"], inst["facilities"]
    names = [f["name"] for f in F]
    keep = [j for j, nm in enumerate(names) if not re.match(r"^km\d+\.r[12]\.", nm)]
    Call = np.fromfile(D / "costs.bin", dtype="<i4").astype(np.int64).reshape(len(F), n)
    C = Call[keep]; O = np.array([F[j]["open"] for j in keep], dtype=np.int64); m = len(keep)
    nm = [names[j] for j in keep]; frame = inst["record_framing"] * n
    none, cover = nm.index("none"), nm.index("cover")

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

    cov = int(C[cover].sum() + O[cover] + frame)
    full, nd = total(solve(C, O.astype(np.float64)))
    base = {"family": inst["family"], "candidates": m, "candidates_all": len(F), "records": n, "cover": cov}
    rows.append(dict(base, rule="encode-free-full", fraction=1.0, seed=0, total_model=full, dicts=nd,
                     trial_encodes_per_record=m, vs_cover=round(full / cov, 4)))
    for f in (0.05, 0.1):
        for seed in range(5):
            idx = np.random.default_rng(1700 + seed).choice(n, size=max(8, int(round(f * n))), replace=False)
            t, nd = total(solve(C[:, idx], O * (len(idx) / n)))
            rows.append(dict(base, rule="encode-free-sampled-open", fraction=f, seed=seed, total_model=t, dicts=nd,
                             trial_encodes_per_record=round(len(idx) / n * m + nd + 1, 2), vs_cover=round(t / cov, 4)))
    for r in rows:
        if r["family"] == inst["family"]:
            print(f"{r['family']:9s} {r['rule']:25s} f={r['fraction']:<5} s={r['seed']} {r['total_model']:>12,d} dicts={r['dicts']:2d} enc/rec={r['trial_encodes_per_record']:<6} vs_cover={r['vs_cover']}")
with open(OUT, "a") as fo:
    for r in rows: fo.write(json.dumps(r) + "\n")
