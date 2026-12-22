#!/usr/bin/env python3
"""sumcol.py FILE.. [@all]: retained-collection lifecycle; authoritative = allocated bytes without the disposable plan cache"""
import json, sys
print("%-9s %2s %6s %8s | %8s %8s %6s | %7s %6s | %8s %6s %6s | %8s %6s | %7s %6s" % ("arm", "e", "obj", "live KB", "auth KB", "mean KB", "plan", "cpu s", "rssMB", "cold ms", "p50", "p99", "warm ms", "p99", "range", "p99"))
for f in [a for a in sys.argv[1:] if a[0] != "@"]:
    run = []
    for l in open(f):
        r = json.loads(l)
        if "col" in r: run.append(r)
        elif r.get("phase") == "verify-deep" and run:
            assert r["ok"], r
            A = lambda x: (x["alloc"]["total"] - x["alloc"].get("plan-cache", 0)) / 1e3
            for z in run if "@all" in sys.argv else run[-1:]:
                k = run.index(z) + 1
                print("%-9s %2d %6d %8.0f | %8.0f %8.0f %6.0f | %7.1f %6.0f | %8.0f %6.2f %6.2f | %8.0f %6.2f | %7.0f %6.2f" % (r["arm"], z["col"], z["objects"], z["logical"] / 1e3, A(z), sum(map(A, run[:k])) / k, z["alloc"].get("plan-cache", 0) / 1e3, sum(x["maint_cpu"] for x in run[:k]), max(x["hwm"] for x in run[:k]) / 1e6, z["cold_ms"], z["cold_p50"], z["cold_p99"], z["warm_ms"], z["warm_p99"], z["range_ms"], z["range_p99"]))
            run = []
