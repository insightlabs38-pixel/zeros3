#!/usr/bin/env python3
"""Analyze TestF18Price rows: estimate calibration, rank agreement and the byte cost of choosing a delta program by
the sampled estimate instead of the full trial encode. usage: price_analyze.py price.jsonl [est|est_entropy]"""
import json, sys, statistics as st, collections
rows = [json.loads(l) for l in open(sys.argv[1]) if '"F18_PRICE"' in l]
E = sys.argv[2] if len(sys.argv) > 2 else "est"
fams = collections.defaultdict(list)
for r in rows:
    fams[r["key"].split("/")[0]].append(r)

def rank(xs):
    o = sorted(range(len(xs)), key=lambda i: xs[i]); rk = [0] * len(xs)
    for p, i in enumerate(o): rk[i] = p
    return rk

def spearman(a, b):
    if len(a) < 3: return None
    ra, rb = rank(a), rank(b); n = len(a)
    return 1 - 6 * sum((x - y) ** 2 for x, y in zip(ra, rb)) / (n * (n * n - 1))

print(f"estimator: {E}")
print("family   rows verified  est/true median [p10,p90]  match ms  est ms  enc ms (median per program)")
for f, rs in fams.items():
    q = sorted(r[E] / r["true_bytes"] for r in rs)
    print(f"{f:9}{len(rs):5}{sum(r['verified'] for r in rs):9}   {st.median(q):.3f} [{q[len(q)//10]:.3f},{q[9*len(q)//10]:.3f}]"
          f"   {st.median(r['match_ns'] for r in rs)/1e6:8.1f}{st.median(r['est_ns'] for r in rs)/1e6:8.2f}"
          f"{st.median(r['enc_ns'] for r in rs)/1e6:8.1f}")
print("\nper target: choose (base, locality) by the estimate vs by the trial encode")
print("family   targets  same pick  loss bytes (sum)  loss % of best (max)  spearman median  top2-by-est holds best")
tot = collections.Counter()
for f, rs in fams.items():
    by = collections.defaultdict(list)
    for r in rs: by[(r["key"], r["target"])].append(r)
    same = hold2 = 0; loss = 0; worst = 0.0; rhos = []; best_sum = 0
    for k, g in by.items():
        bt = min(g, key=lambda r: r["true_bytes"]); be = min(g, key=lambda r: r[E])
        same += be is bt or be["true_bytes"] == bt["true_bytes"]
        loss += be["true_bytes"] - bt["true_bytes"]; best_sum += bt["true_bytes"]
        worst = max(worst, (be["true_bytes"] - bt["true_bytes"]) / bt["true_bytes"])
        top2 = sorted(g, key=lambda r: r[E])[:2]
        hold2 += min(r["true_bytes"] for r in top2) == bt["true_bytes"]
        rho = spearman([r[E] for r in g], [r["true_bytes"] for r in g])
        if rho is not None: rhos.append(rho)
    tot["targets"] += len(by); tot["loss"] += loss; tot["best"] += best_sum
    print(f"{f:9}{len(by):8}{same:10}{loss:17,}  {100*loss/best_sum:6.2f}% ({100*worst:.1f}%){st.median(rhos):17.3f}{hold2:12}/{len(by)}")
print(f"all: loss {tot['loss']:,} B on best {tot['best']:,} B ({100*tot['loss']/tot['best']:.2f}%)")
print("\nper (target, base): choose the locality by the estimate vs by the trial encode")
for f, rs in fams.items():
    by = collections.defaultdict(list)
    for r in rs: by[(r["key"], r["target"], r["base"])].append(r)
    loss = sum(min(g, key=lambda r: r[E])["true_bytes"] - min(r["true_bytes"] for r in g) for g in by.values())
    best = sum(min(r["true_bytes"] for r in g) for g in by.values())
    l32 = sum(next(r for r in g if r["loc"] == 32)["true_bytes"] - min(r["true_bytes"] for r in g) for g in by.values())
    print(f"{f:9} pairs {len(by):4}  loss by estimate {loss:12,} B ({100*loss/best:.2f}%)  loss of fixed locality 32 {l32:12,} B ({100*l32/best:.2f}%)")
