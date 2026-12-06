#!/usr/bin/env python3
"""DF45 frozen rules R1-R8 (FROZEN.md) over a holdout output directory. usage: python3 -I rules45.py OUT"""
import glob, json, os, statistics, sys
from collections import defaultdict
OUT = sys.argv[1]
M = int(open(os.path.join(OUT, "budget.txt")).read().split("=")[1])
recs, ends = defaultdict(dict), {}
for p in glob.glob(os.path.join(OUT, "lane-*.jsonl")):
    for l in open(p):
        r = json.loads(l)
        if r["phase"] == "optimize":
            recs[r["lane"]][r["epoch"]] = r
        elif r["phase"] == "end":
            ends[r["lane"]] = r
lanes = sorted(l for l in recs if l in ends)
epochs = sorted(recs[lanes[0]])
kind = lambda l: l.rsplit("-r", 1)[0]
med = lambda k, e: statistics.median(recs[l][e]["cpu_s"] for l in lanes if kind(l) == k)
S = lambda k, es: sum(med(k, e) for e in es)
P = lambda l, e, f: (recs[l][e].get("reuse") or {}).get(f, 0)
res = []
def rule(rid, ok, detail):
    res.append((rid, ok, detail)); print(f"{rid}\t{'PASS' if ok else 'FAIL'}\t{detail}")
shas = {e: {recs[l][e].get("plan_sha") for l in lanes} for e in epochs}
vok = all(ends[l]["verify_rc"] == 0 and (ends[l].get("verify") or {}).get("missing") == 0 and (ends[l].get("verify") or {}).get("corrupt") == 0 for l in lanes)
rule("R1", all(len(v) == 1 for v in shas.values()) and vok, f"lanes {len(lanes)}; epochs with >1 plan digest: {[e for e, v in shas.items() if len(v) > 1]}; verify ok: {vok}")
a, b = S("prod", [7, 12]), S("exe", [7, 12])
rule("R2", a <= 0.45 * b, f"prod {a:.2f} / exe {b:.2f} = {a / b:.3f}")
a, b = S("prod", [4]), S("exe", [4])
rule("R3", a <= 1.20 * b, f"prod {a:.2f} / exe {b:.2f} = {a / b:.3f}")
prods = [l for l in lanes if kind(l) == "prod"]
ok = all(P(l, 9, "option_hits") == 0 and P(l, 9, "option_misses") > 0 and P(l, 7, "option_misses") == 0 and P(l, 12, "option_misses") == 0 for l in prods)
rule("R4", ok, "; ".join(f"{l}: e9 P {P(l, 9, 'option_hits')}/{P(l, 9, 'option_misses')} e7 miss {P(l, 7, 'option_misses')} e12 miss {P(l, 12, 'option_misses')}" for l in prods))
a, b, c = S("prod", epochs), S("exe", epochs), S("off", epochs)
rule("R5", a <= 0.90 * b and a <= c, f"prod {a:.2f} / exe {b:.2f} = {a / b:.3f}; off {c:.2f}")
a, b = S("prod", [0, 1, 2, 3]), S("exe", [0, 1, 2, 3])
rule("R6", a <= 1.30 * b, f"prod {a:.2f} / exe {b:.2f} = {a / b:.3f}")
v, r = f"val{M}", f"ref{M}"
a, b = S(v, epochs), S(r, epochs)
peak = max(recs[l][e]["plancache"] for l in lanes if kind(l) == v for e in epochs)
rule("R7", a <= 0.85 * b and peak <= M << 20, f"{v} {a:.2f} / {r} {b:.2f} = {a / b:.3f}; peak {peak} <= {M << 20}")
pe = statistics.median(ends[l]["plancache"] for l in lanes if kind(l) == "prod")
ee = statistics.median(ends[l]["plancache"] for l in lanes if kind(l) == "exe")
rule("R8", pe <= 1.10 * ee, f"prod {pe} / exe {ee} = {pe / ee:.3f}")
print("ALL PASS" if all(x[1] for x in res) else "FAILED: " + ",".join(x[0] for x in res if not x[1]))
