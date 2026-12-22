#!/usr/bin/env python3
"""sumlife.py LIFE.jsonl..: one line per arm and run (12-epoch s3panel life lane)"""
import json, sys
print("%-10s %8s %8s %8s | %7s %7s %7s | %7s %7s | %6s %8s %8s %8s" % ("arm", "maintCPU", "maint_s", "maintWR", "auth@7", "plan@7", "tot@7", "auth", "plan", "hwmMB", "coldp99", "warmp99", "warmcpu"))
for f in sys.argv[1:]:
    run = []
    for l in open(f):
        r = json.loads(l)
        if "epoch" in r: run.append(r)
        elif r.get("phase") == "verify-deep":
            assert r["ok"], r
            s = lambda k: sum(x[k] for x in run); pc = lambda x: x["alloc"].get("plan-cache", 0) / 1e6
            e7 = next(x for x in run if x["epoch"] == 7); z = run[-1]; t = lambda x: x["alloc"]["total"] / 1e6
            print("%-10s %8.1f %8.1f %8.0f | %7.1f %7.1f %7.1f | %7.1f %7.1f | %6.0f %8.1f %8.1f %8.2f" % (r["arm"], s("maint_cpu"), s("maint_s"), s("maint_wr") / 1e6, t(e7) - pc(e7), pc(e7), t(e7), t(z) - pc(z), pc(z), max(x["hwm"] for x in run) / 1e6, z["cold_rel_p99"], z["warm_rel_p99"], z["warm_read_cpu"]))
            run = []
