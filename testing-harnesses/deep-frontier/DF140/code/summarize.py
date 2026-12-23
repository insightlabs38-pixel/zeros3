#!/usr/bin/env python3
"""Medians per workload and arm of the lab's JSON lines. usage: summarize.py ENGINE_RUNS PROTOTYPE_RUNS [EXTERNAL_RUNS]"""
import json, statistics as st, sys
from collections import defaultdict
rows = defaultdict(list)
for i, p in enumerate(sys.argv[1:4]):
    for l in open(p):
        r = json.loads(l)
        arm = r['arm'] if i != 1 else 'F46 prototype'
        rows[r['workload'], 'candidate' if i == 0 and arm.startswith('vol') else arm].append(r)
def med(rs, k, d=1.0):
    return st.median(r[k] / d for r in rs)
print('| workload | arm | n | commit CPU ms (spread) | wall ms | end MB | settled MB | cold read p50/p95 ms | RSS MB | exact |')
print('|---|---|---|---|---|---|---|---|---|---|')
for (w, a), rs in sorted(rows.items()):
    cpu = [r['commit_cpu_ms_total'] for r in rs]
    ext = 'settled_alloc' not in rs[0]
    ex = ('%d/%d sampled' % (sum(sum(r['exact_sampled'].values()) for r in rs), sum(len(r['exact_sampled']) for r in rs)) if ext
          else '%d/%d' % (sum(r['exact_gens'] for r in rs), sum(r['gens'] for r in rs)) + ('' if all(r['settled_verify_deep_ok'] for r in rs) else ' VERIFY FAILED'))
    print('| %s | %s | %d | %.0f (%.0f-%.0f) | %.0f | %.1f | %s | %s | %s | %s |' % (w, a, len(rs), st.median(cpu), min(cpu), max(cpu),
          med(rs, 'commit_wall_ms_total'), med(rs, 'end_alloc', 1e6), '-' if ext else '%.1f' % med(rs, 'settled_alloc', 1e6),
          '-' if ext else '%.3f/%.3f' % (med(rs, 'read_head_cold_p50_ms'), med(rs, 'read_head_cold_p95_ms')),
          '-' if ext else '%.0f' % med(rs, 'rss_hwm', 1 << 20), ex))
