#!/usr/bin/env python3
"""Summarize trial rows: per (store, damage, scheme): exact/total, median repair wall, cpu, maxrss, helper/check bytes."""
import json, sys, statistics
from collections import defaultdict
rows = [json.loads(l) for f in sys.argv[1:] for l in open(f) if l.startswith('{')]
g = defaultdict(list)
for r in rows:
    if r.get('exp') != 'trial':
        continue
    g[(r['store'].split('/')[-1], r['damage'], r['scheme'])].append(r)
med = lambda v: statistics.median(v) if v else 0
print('| store | damage | scheme | exact | repair wall s (med) | CPU s | max RSS MB | helper/peer MB | check MB |')
print('|---|---|---|---|---|---|---|---|---|')
for (st, d, s), rs in sorted(g.items()):
    ex = sum(1 for r in rs if r['exact'])
    rep = [r.get('rep', {}) for r in rs]
    helper = med([x.get('helper_bytes_read', x.get('payload_fetched') or 0) or 0 for x in rep]) / 1e6
    check = med([x.get('check_bytes_read', 0) or 0 for x in rep]) / 1e6
    print(f"| {st} | {d} | {s} | {ex}/{len(rs)} | {med([r['wall_s'] for r in rs]):.3f} | {med([r['cpu_s'] for r in rs]):.3f} | {med([r['maxrss_kb'] for r in rs])/1024:.0f} | {helper:.2f} | {check:.1f} |")
