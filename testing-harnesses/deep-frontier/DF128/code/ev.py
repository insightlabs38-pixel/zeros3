#!/usr/bin/env python3
"""ev.py EVENTS.jsonl: where planning work repeats (events of a lab.py build). Repeats are by content identity:
'slice' = again within one slice, 'proc' = again in a later slice of the same process, 'all' = again after a restart."""
import json, sys, collections
ev = [json.loads(l) for l in open(sys.argv[1])]
def rep(kind, key, size="n"):
    seen_s, seen_p, seen_a = set(), set(), set()
    n = collections.Counter(); b = collections.Counter(); ns = collections.Counter()
    for e in ev:
        if e["e"] != kind: continue
        k = key(e); s = (e["pid"], e["s"], k); p = (e["pid"], k)
        c = "slice" if s in seen_s else "proc" if p in seen_p else "all" if k in seen_a else "first"
        seen_s.add(s); seen_p.add(p); seen_a.add(k)
        c = c + ("/apply" if e["ap"] else "")
        n[c] += 1; b[c] += e[size]; ns[c] += e["ns"]
    for c in sorted(n): print("  %-6s %-12s %6d calls %9.1f MB %7.2f s" % (kind, c, n[c], b[c] / 1e6, ns[c] / 1e9))
    print("  %-6s %-12s %6d calls %9.1f MB %7.2f s" % (kind, "TOTAL", sum(n.values()), sum(b.values()) / 1e6, sum(ns.values()) / 1e9))
sl = [e["r"] | {"s": e["s"], "pid": e["pid"]} for e in ev if e["e"] == "slice"]
tot = lambda k: sum(r[k] or 0 for r in sl)
print("slices %d (deferred %d, no change %d)  cpu %.1f  wall %.1f = candidates %.1f + search %.1f + apply %.1f + rest; work %.0f MB, encodes %d, applied %d" % (
    len(sl), sum(r["deferred"] > 0 for r in sl), sum(r["applied"] + r["retired"] == 0 and r["deferred"] == 0 for r in sl), tot("cpu"), tot("sec"), tot("cand_s"), tot("search_s"), tot("apply_s"), tot("work") / 1e6, tot("encodes"), tot("applied")))
q = [r for r in sl if r["encodes"] == 0 and r["applied"] == 0]
print("slices without an encode or a publication: %d, cpu %.1f" % (len(q), sum(r["cpu"] for r in q)))
for k in ("feature", "shortlist", "option", "layout", "read"):
    print("  cache %-9s hits %6d misses %6d" % (k, sum((r["reuse"] or {}).get(k + "_hits", 0) for r in sl), sum((r["reuse"] or {}).get(k + "_misses", 0) for r in sl)))
print("  cache written %.1f MB" % (sum((r["reuse"] or {}).get("written_bytes", 0) for r in sl) / 1e6))
rep("idx", lambda e: e["id"]); rep("load", lambda e: e["id"]); rep("enc", lambda e: (e["t"], e["b"], e["out"]))
m = [e for e in ev if e["e"] == "match"]
print("  match %d calls %.1f MB of targets %.2f s" % (len(m), sum(e["n"] for e in m) / 1e6, sum(e["ns"] for e in m) / 1e9))
if len(sys.argv) > 2:
    for r in sl: print({k: (round(v, 2) if isinstance(v, float) else v) for k, v in r.items() if k not in ("reuse", "disc")})
