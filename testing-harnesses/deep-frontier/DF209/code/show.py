#!/usr/bin/env python3
"""show.py RAW...   per set and arm: medians over rounds, summed over the steps"""
import json, statistics as st, sys
rows = [json.loads(l) for f in sys.argv[1:] for l in open(f) if l.startswith("{")]
print(f"{'set':8} {'arm':9} {'wall s':>7} {'max/min':>8} {'sent MB':>8} {'disk MB':>8} {'client s':>8} {'server s':>8} {'RSS MB':>7}  exact")
for s, a in sorted({(r["set"], r["arm"]) for r in rows}):
    x = [r for r in rows if (r["set"], r["arm"]) == (s, a)]; steps = sorted({r["to"] for r in x})
    m = lambda k: sum(st.median([r[k] for r in x if r["to"] == t]) for t in steps)
    sums = [sum(r["wall_ms"] for r in x if r["round"] == n) for n in sorted({r["round"] for r in x})]
    print(f"{s:8} {a:9} {m('wall_ms')/1000:7.2f} {max(sums)/min(sums):8.2f} {m('sent')/1e6:8.1f} {m('disk_written')/1e6:8.1f} {m('client_cpu'):8.2f} {m('server_cpu'):8.2f} {max(r['rss_kb'] for r in x)/1000:7.0f}  {all(r['exact'] for r in x)}")
