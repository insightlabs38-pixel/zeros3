#!/usr/bin/env python3
# Medians of the lab's rows (lab.jsonl of one or more runs): summary.py DIR...
import json, sys, statistics as st
rows = []
for d in sys.argv[1:]:
    for l in open(d + "/lab.jsonl"):
        r = json.loads(l); r["run"] = d; rows.append(r)
med = lambda xs: st.median(xs) if xs else float("nan")
for wl in ("git", "synthetic"):
    for s in ("latest", "window"):
        b = [r for r in rows if r["wl"] == wl and r["arm"] == "build" and r["state"] == s]
        if not b:
            continue
        steps = sorted({r["step"] for r in b})
        print("%s %s build (per step, median over runs): wall ms %s" % (wl, s, [round(med([r["wall_ms"] for r in b if r["step"] == i])) for i in steps]))
        last = [r for r in b if r["step"] == steps[-1]]
        print("   last build: suffix %d B, read %d B, written %d B, cpu %.0f ms, alloc %.0f MB, runs %d" % (last[0]["suffix"], med([r["read"] for r in last]),
              med([r["written"] for r in last]), med([r["cpu_ms"] for r in last]), med([r["alloc_mb"] for r in last]), last[0]["runs"]))
        rb = [r for r in rows if r["wl"] == wl and r["arm"] == "rebuild" and r["state"] == s]
        print("   rebuild of the whole prefix: wall %.0f ms, cpu %.0f, alloc %.0f MB, read %d; state %d B; 10 builds wrote %d B in %.0f ms; stream %d B" % (
              med([r["wall_ms"] for r in rb]), med([r["cpu_ms"] for r in rb]), med([r["alloc_mb"] for r in rb]), rb[0]["read"], rb[0]["incremental_state_bytes"],
              rb[0]["incremental_written"], med([r["incremental_wall_ms"] for r in rb]), rb[0]["stream_bytes"]))
    for q in ("keys", "windows"):
        for a in ("state", "index", "replay"):
            rr = [r for r in rows if r["wl"] == wl and r.get("query") == q and r["arm"] == a]
            if rr:
                print("  %-7s %-6s wall %8.1f ms (%.1f-%.1f)  cpu %8.1f  read %10d B  alloc %7.1f MB  entries %d" % (q, a, med([r["wall_ms"] for r in rr]),
                      min(r["wall_ms"] for r in rr), max(r["wall_ms"] for r in rr), med([r["cpu_ms"] for r in rr]), med([r["read"] for r in rr]),
                      med([r["alloc_mb"] for r in rr]), rr[0]["entries"]))
