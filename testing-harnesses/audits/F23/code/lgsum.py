# lgsum.py OPS_JSONL [LANE]: per lane and class: ops, exact/mismatch/errors,
# bytes, latency p50/p95/p99/max (ms) and TTFB p50/p99.
import json, sys, collections
rows = collections.defaultdict(list)
for l in open(sys.argv[1]):
    d = json.loads(l)
    if len(sys.argv) > 2 and d["lane"] != sys.argv[2]:
        continue
    rows[(d["lane"], d["class"])].append(d)
def q(xs, p):
    xs = sorted(xs); return round(xs[min(len(xs) - 1, int(p * len(xs)))], 1) if xs else None
for (lane, cls), ds in sorted(rows.items()):
    ms = [d["ms"] for d in ds]; tt = [d["ttfb_ms"] for d in ds]
    print(json.dumps({"lane": lane, "class": cls, "ops": len(ds), "exact": sum(d["exact"] for d in ds),
        "errors": sum(1 for d in ds if d.get("err")), "bytes": sum(d["bytes"] for d in ds),
        "p50": q(ms, .5), "p95": q(ms, .95), "p99": q(ms, .99), "max": max(ms) if ms else None,
        "ttfb_p50": q(tt, .5), "ttfb_p99": q(tt, .99)}))
