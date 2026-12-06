#!/usr/bin/env python3
"""DF42 rule evaluation over attribution rows (code/zeros3_df42attr_test.go). usage: rules.py attr.jsonl
Tags are arm/family/rep. A cell's ratio is cand/inc of the mean over reps (FROZEN.md)."""
import json, sys, math, collections
rows = [json.loads(l) for l in open(sys.argv[1])]
cpu = collections.defaultdict(lambda: collections.defaultdict(list))
rss = collections.defaultdict(lambda: collections.defaultdict(list))
pcover = []
for r in rows:
    arm, fam, rep = r["tag"].split("/")
    if r.get("pc") and r["pc"]["Bytes"] > r["pc"]["Budget"]:
        pcover.append(r["tag"])
    if r["route"] == "process":
        rss[(fam, rep)][arm].append(r["maxrss_kb"]); continue
    cpu[(fam, r["route"], r["cell"])][arm].append(r["cpu_us_op"])
mean = lambda x: sum(x) / len(x)
gm = lambda x: math.exp(sum(map(math.log, x)) / len(x)) if x else float("nan")
delta = lambda route: route.split("hist-")[-1] in ("xd", "zw12", "zw3")
cells = {k: (mean(v["inc"]), mean(v["cand"])) for k, v in cpu.items() if v["inc"] and v["cand"]}
def show(name, ok, detail): print(f"{name}: {'PASS' if ok else 'FAIL'}  {detail}")
warm = {"r4k-warm", "r64k-warm", "hot4k", "seq64k"}
r2 = {k: c / i for k, (i, c) in cells.items() if delta(k[1]) and k[2] in warm}
fams = sorted({k[0] for k in r2})
pf = {f: gm([v for k, v in r2.items() if k[0] == f]) for f in fams}
show("R2 warm delta", bool(r2) and gm(list(r2.values())) <= 0.60 and all(v <= 0.85 for v in pf.values()),
     f"geomean {gm(list(r2.values())):.3f} over {len(r2)} cells; per family " + ", ".join(f"{f} {v:.3f}" for f, v in pf.items()))
r3 = [c / i for k, (i, c) in cells.items() if delta(k[1]) and k[2] in ("r1m-warm", "whole-warm")]
show("R3 large delta", gm(r3) <= 1.0, f"geomean {gm(r3):.3f} over {len(r3)} cells")
r4 = [(i, c) for k, (i, c) in cells.items() if delta(k[1]) and k[2] == "r4k-cold"]
s4 = sum(c for _, c in r4) / sum(i for i, _ in r4) if r4 else float("nan")
show("R4 cold delta", s4 <= 1.05, f"sum ratio {s4:.3f} over {len(r4)} cells")
r5 = collections.defaultdict(lambda: [0.0, 0.0])
for k, (i, c) in cells.items():
    if not delta(k[1]):
        r5[k[0]][0] += i; r5[k[0]][1] += c
tot = sum(c for _, c in r5.values()) / max(1e-9, sum(i for i, _ in r5.values()))
show("R5 other routes", all(c / i <= 1.07 for i, c in r5.values()) and tot <= 1.03, f"all {tot:.3f}; " + ", ".join(f"{f} {c/i:.3f}" for f, (i, c) in sorted(r5.items())))
rr = [mean(v["cand"]) / mean(v["inc"]) for v in rss.values() if v["inc"] and v["cand"]]
show("R6 memory", not pcover and rr and gm(rr) <= 1.05 and max(rr) <= 1.15,
     f"cache over budget in {len(pcover)} rows; maxrss geomean {gm(rr):.3f} worst {max(rr) if rr else float('nan'):.3f} ({len(rr)})")
print("\ncells (family route cell inc_us cand_us ratio):")
for k in sorted(cells):
    i, c = cells[k]
    print(f"  {k[0]:9s} {k[1]:9s} {k[2]:10s} {i:10.0f} {c:10.0f} {c/i:6.3f}")
