#!/usr/bin/env python3
"""sumcoll.py FILE..: allocated MB of a collection after ingest, convergence and quiet; maintenance CPU; peak RSS"""
import json,sys
for f in sys.argv[1:]:
    for l in open(f):
        r=json.loads(l)
        if "objects" in r:
            t=lambda a:(a["total"]-a.get("plan-cache",0))/1e3
            q=r.get("quiet",{}).get("alloc",r["alloc"])
            last="%-5s %5d obj %8.0f KB | ingest %7.0f conv %7.0f quiet %7.0f (plan %4.0f) KB | maint %5.1f s cpu %5.1f quiet cpu %5.1f | rss %4.0f"%(r["arm"],r["objects"],r["logical"]/1e3,t(r["alloc_ingest"]),t(r["alloc"]),t(q),q.get("plan-cache",0)/1e3,r["maint_s"],r["maint_cpu"],r.get("quiet",{}).get("cpu",0),r["hwm"]/1e6)
        elif r.get("phase")=="verify-deep": print(last, "ok" if r["ok"] else "VERIFY FAILED")
