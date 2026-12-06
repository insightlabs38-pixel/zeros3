#!/usr/bin/env python3
"""DF45 timeline summary: per lane and epoch optimize CPU, plan identity across lanes, P/D hits and misses; upgrade
epochs (the first pass of each new binary) separately. usage: python3 -I summarize.py OUT_DIR"""
import glob, json, os, statistics, sys
from collections import defaultdict
recs = defaultdict(dict)
ends = {}
for p in sorted(glob.glob(os.path.join(sys.argv[1], "lane-*.jsonl"))):
    for l in open(p):
        r = json.loads(l)
        if r["phase"] == "optimize":
            recs[r["lane"]][r["epoch"]] = r
        elif r["phase"] == "end":
            ends[r["lane"]] = r
lanes = sorted(l for l in recs if l in ends)  # complete lanes only
epochs = sorted(recs[lanes[0]])
up = [e for e in epochs if e > 0 and recs[lanes[0]][e]["bin"] != recs[lanes[0]][e - 1]["bin"]]
print("upgrade epochs:", up, " binaries:", [recs[lanes[0]][e]["bin"] for e in epochs])
bad = [(e, {l: recs[l][e].get("plan_sha") for l in lanes}) for e in epochs if len({recs[l][e].get("plan_sha") for l in lanes}) > 1]
pk = defaultdict(lambda: defaultdict(list))  # final plan-cache bytes and P misses per lane kind
for l in lanes:
    k = l.rsplit("-r", 1)[0]
    pk[k]["pc"].append(ends[l]["plancache"])
    pk[k]["pmiss"].append(sum((recs[l][e].get("reuse") or {}).get("option_misses", 0) for e in epochs))
    pk[k]["peak"].append(max(recs[l][e]["plancache"] for e in epochs))
print("plan identity across lanes:", "ALL EQUAL" if not bad else f"DIFFER at {bad}")
for l in lanes:
    v = ends.get(l, {}).get("verify") or {}
    print(f"{l}: verify_rc={ends.get(l, {}).get('verify_rc')} missing={v.get('missing')} corrupt={v.get('corrupt')} plancache={ends.get(l, {}).get('plancache')}")
by = defaultdict(lambda: defaultdict(list))
for l in lanes:
    kind = l.rsplit("-r", 1)[0]
    for e in epochs:
        by[kind][e].append(recs[l][e]["cpu_s"])
print("epoch bin " + " ".join(f"{k:>8}" for k in sorted(by)))
for e in epochs:
    print(f"{e:5} {recs[lanes[0]][e]['bin']:>3} " + " ".join(f"{statistics.median(by[k][e]):8.2f}" for k in sorted(by)) + ("  <- upgrade" if e in up else ""))
for name, es in (("all", epochs), ("upgrade", up)):
    tot = {k: sum(statistics.median(by[k][e]) for e in es) for k in by}
    print(f"sum {name:8} " + " ".join(f"{k}={tot[k]:.2f}" for k in sorted(tot)),
          f" prod/exe={tot.get('prod', 0) / max(tot.get('exe', 1e-9), 1e-9):.3f} prod/off={tot.get('prod', 0) / max(tot.get('off', 1e-9), 1e-9):.3f}")
for k in sorted(pk):
    print(f"{k}: final plan-cache bytes {pk[k]['pc']}, peak {pk[k]['peak']}, P misses over the timeline {pk[k]['pmiss']}")
for l in lanes:
    if l.startswith("prod"):
        print(l, "P hits/misses by epoch:", [(e, (recs[l][e].get("reuse") or {}).get("option_hits"), (recs[l][e].get("reuse") or {}).get("option_misses")) for e in epochs])
