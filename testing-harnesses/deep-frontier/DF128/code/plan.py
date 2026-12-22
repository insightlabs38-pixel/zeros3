#!/usr/bin/env python3
"""plan.py OUT.jsonl STORE[,STORE..] LABEL=BIN...[@REPS]: dry optimize passes over the same stores without a plan cache
(interleaved): planned bytes and objective, candidate / search seconds, process CPU and peak RSS. EXTRA= extra flags."""
import json, os, resource, statistics as st, subprocess, sys
out, stores, arms = sys.argv[1], sys.argv[2].split(","), [a.split("=", 1) for a in sys.argv[3:] if "=" in a]
reps = next((int(a[1:]) for a in sys.argv[3:] if a[0] == "@"), 3)
print("%-10s %-8s %7s %7s %6s | %10s %10s %7s %6s %s" % ("store", "arm", "cpu", "cand_s", "rssMB", "bytes", "objective", "encodes", "opts", "deltas/cdc depth"))
with open(out, "a") as f:
    for s in stores:
        rows = {}
        for r in range(reps):
            for l, b in arms if r % 2 == 0 else arms[::-1]:
                p = subprocess.Popen([b, "authority", "optimize", "-store", s] + os.environ.get("EXTRA", "").split(), stdout=subprocess.PIPE, env=dict(os.environ, ZEROS3_PLAN_CACHE=os.environ.get("PC", "off")))
                o = p.stdout.read(); _, rc, u = os.wait4(p.pid, 0); assert rc == 0, (l, s, o[-300:])
                j = json.loads(o); q = j["planned"]
                row = dict(store=os.path.basename(s), arm=l, cpu=u.ru_utime + u.ru_stime, cand=j["candidate_seconds"], search=j["search_seconds"], rss=u.ru_maxrss / 1e3, bytes=q["bytes"], obj=q["objective"], enc=j["encodes"], opts=j["options"], deltas=q.get("deltas"), cdc=q.get("cdc"), depth=q.get("max_depth"), verified=j["discovery"]["verified_matches"])
                f.write(json.dumps(row) + "\n"); rows.setdefault(l, []).append(row)
        for l, rs in rows.items():
            m = lambda k: st.median(x[k] for x in rs)
            print("%-10s %-8s %7.2f %7.2f %6.0f | %10d %10d %7d %6d %s/%s %s" % (rs[0]["store"], l, m("cpu"), m("cand"), m("rss"), rs[0]["bytes"], rs[0]["obj"], rs[0]["enc"], rs[0]["opts"], rs[0]["deltas"], rs[0]["cdc"], rs[0]["depth"]), flush=True)
            assert len({x["bytes"] for x in rs}) == 1, "plan not deterministic"
