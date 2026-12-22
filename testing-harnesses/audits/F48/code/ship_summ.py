#!/usr/bin/env python3
"""Summarize ship.py rows: per (gen, arm) totals over steps 1..N (step 0 is the bootstrap) and step-0 bootstrap."""
import json, sys, collections
rows = [json.loads(l) for f in sys.argv[1:] for l in open(f)]
by = collections.defaultdict(list)
fin = {}
for r in rows:
    if 'final_verify_deep' in r:
        fin[(r['gen'], r['arm'])] = r
    else:
        by[(r['gen'], r['arm'])].append(r)
print(f"{'gen':10} {'arm':10} {'boot MB':>8} {'boot s':>7} {'inc MB':>8} {'inc s':>7} {'inc cpu':>7} {'inc wr MB':>9} {'p95 s':>6} {'B MB':>7} exact deep")
for (g, a), rs in sorted(by.items()):
    rs.sort(key=lambda r: r['step'])
    b, inc = rs[0], rs[1:]
    art = lambda r: r.get('artifact_bytes', 0)
    walls = sorted(r['wall_s'] for r in inc)
    p95 = walls[min(len(walls) - 1, int(0.95 * len(walls)))] if walls else 0
    ok = all(r['check']['ok'] for r in rs)
    f = fin.get((g, a), {})
    print(f"{g:10} {a:10} {art(b)/1e6:8.2f} {b['wall_s']:7.3f} {sum(map(art, inc))/1e6:8.2f} {sum(r['wall_s'] for r in inc):7.2f} {sum(r['cpu_s'] for r in inc):7.2f} {sum(r['write_bytes'] for r in inc)/1e6:9.1f} {p95:6.3f} {f.get('B_alloc', 0)/1e6:7.1f} {ok} {f.get('final_verify_deep')}")
