#!/usr/bin/env python3
"""H4 dev selection: per dev workload, normalize commit CPU, settled bytes and cold head read p50 to blk:4194304,
sum over workloads (lower is better)."""
import json, sys
from collections import defaultdict
rows = defaultdict(dict)
for p in sys.argv[1:]:
    for l in open(p):
        r = json.loads(l)
        if 'settled_alloc' in r:
            rows[r['workload']][r['arm']] = r  # last run wins (round 1 supersedes round 0 for the same arm)
score = defaultdict(float)
n = defaultdict(int)
for wl, arms in rows.items():
    b = arms.get('blk:4194304')
    if not b:
        continue
    for a, r in arms.items():
        s = r['commit_cpu_ms_total'] / b['commit_cpu_ms_total'] + r['settled_alloc'] / b['settled_alloc'] + \
            r['read_head_cold_p50_ms'] / max(b['read_head_cold_p50_ms'], 1e-3)
        score[a] += s
        n[a] += 1
for a in sorted(score, key=score.get):
    print(f'{a:22s} workloads {n[a]} score {score[a]:.2f}')
