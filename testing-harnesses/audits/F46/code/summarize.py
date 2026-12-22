#!/usr/bin/env python3
"""Summarize lab JSON lines: one row per (workload, arm), medians over repeats."""
import json, statistics, sys
from collections import defaultdict
rows = defaultdict(list)
for path in sys.argv[1:]:
    for l in open(path):
        r = json.loads(l)
        rows[(r['workload'], r['arm'])].append(r)
cols = [('commit_cpu_ms_total', 'cpu ms'), ('commit_wall_ms_total', 'wall ms'), ('commit_wall_ms_p95', 'p95 ms'),
        ('import_wall_ms', 'import ms'), ('end_alloc', 'end MB'), ('settled_alloc', 'settled MB'),
        ('read_head_cold_p50_ms', 'cold p50'), ('read_oldest_cold_p99_ms', 'old cold p99'), ('rss_hwm', 'RSS MB'), ('exact', 'exact')]
print('| workload | arm | n | ' + ' | '.join(c[1] for c in cols) + ' |')
print('|' + '---|' * (3 + len(cols)))
for (wl, arm), rs in sorted(rows.items()):
    out = []
    for k, _ in cols:
        if k == 'exact':
            v = [r.get('exact_gens', None) for r in rs]
            if v[0] is None:
                v = ['%d/%d' % (sum(r['exact_sampled'].values()), len(r['exact_sampled'])) for r in rs]
            else:
                v = ['%d/%d' % (r['exact_gens'], r['gens']) for r in rs]
            out.append(','.join(sorted(set(v))))
            continue
        vals = [r[k] for r in rs if k in r and r[k] is not None]
        if not vals:
            out.append('-')
            continue
        m = statistics.median(vals)
        if k in ('end_alloc', 'settled_alloc', 'rss_hwm'):
            out.append('%.1f' % (m / 1e6))
        elif isinstance(m, float):
            out.append('%.3f' % m if m < 10 else '%.0f' % m)
        else:
            out.append(str(m))
    print(f'| {wl} | {arm} | {len(rs)} | ' + ' | '.join(out) + ' |')
