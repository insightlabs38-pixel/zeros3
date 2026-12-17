#!/usr/bin/env python3
"""DF42 R7 over DF36 signed-panel rows. usage: panel_rules.py panel.jsonl attr.jsonl
Families with delta routes are those whose attribution rows show an xd/zw route."""
import json, sys, math, collections
rows = [json.loads(l) for l in open(sys.argv[1])]
deltafam = {json.loads(l)["tag"].split("/")[1] for l in open(sys.argv[2])
            if json.loads(l)["route"].split("hist-")[-1] in ("xd", "zw12", "zw3")}
v = collections.defaultdict(lambda: collections.defaultdict(list))
for r in rows:
    v[(r["family"], r["lane"], r["work"])][r["variant"]].append(r)
mean = lambda x: sum(x) / len(x)
gm = lambda x: math.exp(sum(map(math.log, x)) / len(x)) if x else float("nan")
r4k = [mean([r["p50_us"] for r in d["cand"]]) / mean([r["p50_us"] for r in d["inc"]])
       for (f, lane, w), d in v.items() if f in deltafam and lane == "opt" and w == "range4k-warm" and d["inc"] and d["cand"]]
lanes = collections.defaultdict(lambda: [0.0, 0.0])
remote = [0, 0, 0, 0]
for (f, lane, w), d in v.items():
    if not (d["inc"] and d["cand"]):
        continue
    lanes[(f, lane)][0] += mean([r["p50_us"] for r in d["inc"]])
    lanes[(f, lane)][1] += mean([r["p50_us"] for r in d["cand"]])
    if lane == "remote":
        remote[0] += mean([r["gets"] for r in d["inc"]]); remote[1] += mean([r["gets"] for r in d["cand"]])
        remote[2] += mean([r["bytes_in"] for r in d["inc"]]); remote[3] += mean([r["bytes_in"] for r in d["cand"]])
ok = bool(r4k) and gm(r4k) <= 0.85 and all(c / i <= 1.05 for i, c in lanes.values()) and remote[1] <= remote[0] and remote[3] <= remote[2]
print(f"R7 signed panel: {'PASS' if ok else 'FAIL'}  range4k-warm p50 geomean {gm(r4k):.3f} over {len(r4k)} delta families; "
      f"remote GETs {remote[1]:.0f}/{remote[0]:.0f} bytes {remote[3]:.0f}/{remote[2]:.0f}")
for k, (i, c) in sorted(lanes.items()):
    print(f"  {k[0]:9s} {k[1]:7s} sum p50 inc {i:10.0f} cand {c:10.0f} ratio {c/i:.3f}")
