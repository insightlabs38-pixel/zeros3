#!/usr/bin/env python3
"""frontier.py SCORES.tsv FAMILY...: frozen F40 verdicts (FROZEN.md) per family from score40 output."""
import sys
rows = {}
for i, l in enumerate(open(sys.argv[1])):
    f = l.rstrip("\n").split("\t")
    if i == 0:
        hdr = f
        continue
    rows[f[0]] = dict(zip(hdr, f))
num = lambda r, k: float(r[k])

def front(fam, w):
    pts = sorted((num(rows[f"{fam}-{t}"], "dev_w"), num(rows[f"{fam}-{t}"], "bh"))
                 for t in ("arrival", "arrival-m60", "arrival-m75", "arrival-m90") if f"{fam}-{t}" in rows)
    # lower envelope: keep points whose bh falls as writes rise
    env = []
    for p in pts:
        if not env or p[1] < env[-1][1]:
            env.append(p)
    if w <= env[0][0]:
        return env[0][1]
    for (w0, b0), (w1, b1) in zip(env, env[1:]):
        if w <= w1:
            return b0 + (b1 - b0) * (w - w0) / (w1 - w0)
    return env[-1][1]

for fam in sys.argv[2:]:
    a = rows.get(f"{fam}-arrival")
    if not a:
        continue
    print(f"== {fam}")
    for t in ("native-b6g1024", "native-b6g256", "retain-b6g1024", "age-b6g1024", "curhist-g1024", "oracle", "pf-oracle-g1024", "pf-native-m60", "pf-native-m75",
              "arrival-m60", "arrival-m75", "arrival-m90"):
        r = rows.get(f"{fam}-{t}")
        if not r:
            continue
        w, b = num(r, "dev_w"), num(r, "bh")
        fb = front(fam, w)
        print(f"{t:16s} bh {b/num(a,'bh'):.3f}x  dev_w {w/num(a,'dev_w'):.3f}x  vs_frontier {b/fb:.3f}x  dead {r['dead_share']}"
              f"  cpu {num(r,'pass_cpu')/num(a,'pass_cpu'):.2f}x  amp {num(r,'amp')/num(a,'amp'):.2f}x"
              f"  runs_bw {num(r,'runs_bw')/num(a,'runs_bw'):.2f}x  cold_p50 {num(r,'cold_p50_us')/num(a,'cold_p50_us'):.2f}x  check {r['check']}")
    n, o = rows.get(f"{fam}-native-b6g1024"), rows.get(f"{fam}-oracle")
    if n and o:
        dead = lambda r: num(r, "dead_share") * num(r, "bh")
        gap = dead(a) - dead(o)
        print(f"oracle-gap closed by native: {(dead(a) - dead(n)) / gap:.2f}" if gap > 0 else "oracle-gap: none")
