#!/usr/bin/env python3
"""trials.py EVENTS.jsonl..: estimate against envelope for every trial encode, and which trials a solve selected"""
import json, sys
for f in sys.argv[1:]:
    ev = [json.loads(l) for l in open(f)]
    sel = {(e["t"], e["o"]) for e in ev if e["e"] == "sel"}; tr = [e for e in ev if e["e"] == "trial"]
    ns = lambda x: sum(e["ns"] for e in x) / 1e9
    won = [e for e in tr if (e["t"], e["o"]) in sel]
    print("%s: %d trials %.2f s, selected %d %.2f s" % (f.split("/")[-1], len(tr), ns(tr), len(won), ns(won)))
    r = sorted(e["out"] / max(1, e["est"]) for e in tr if e["n"] > 1 << 16)
    if r: print("  envelope/estimate (>64K): min %.3f p5 %.3f p50 %.3f p95 %.3f max %.3f" % (r[0], r[len(r)//20], r[len(r)//2], r[len(r)*19//20], r[-1]))
    for m in (1, .95, .9, .8, .7, .6, .5):
        cut = [e for e in tr if e["est"] * m >= e["cdc"]]
        print("  est*%.2f >= CDC price: %4d trials %6.2f s, selected among them %d; envelope priced below CDC in %d" % (m, len(cut), ns(cut), sum((e["t"], e["o"]) in sel for e in cut), sum(e["phys"] < e["cdc"] for e in cut)))
    best = {}
    for e in tr: best[e["t"]] = min(best.get(e["t"], 1 << 60), e["est"])
    for m in (1.1, 1.25, 1.5, 2, 3):
        cut = [e for e in tr if e["est"] > best[e["t"]] * m + 512]
        print("  est > %.2f x the target's best: %4d trials %6.2f s, selected among them %d" % (m, len(cut), ns(cut), sum((e["t"], e["o"]) in sel for e in cut)))
