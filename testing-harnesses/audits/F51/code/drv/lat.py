#!/usr/bin/env python3
"""Per-tenant latency/throughput summary of f51lab mixed rows. usage: lat.py FILE... (rows with code 200 count; others listed)"""
import json, sys, collections
for f in sys.argv[1:]:
    by = collections.defaultdict(list); bad = collections.Counter(); span = collections.defaultdict(lambda: [1e9, 0])
    for l in open(f):
        r = json.loads(l)
        k = (r['label'], r['tenant'])
        if r['code'] != 200: bad[k] += 1; continue
        by[k].append(r['ms']); sp = span[k]; sp[0] = min(sp[0], r['t0']); sp[1] = max(sp[1], r['t0'] + r['ms'] / 1000)
    for k, v in sorted(by.items()):
        v.sort(); n = len(v); q = lambda p: v[min(n - 1, int(p * n))]
        dur = span[k][1] - span[k][0]; size = None
        print(f'{f} {k[0]:>10} {k[1]:>6}: n={n} ops/s={n/dur:.1f} p50={q(.5):.1f} p95={q(.95):.1f} p99={q(.99):.1f} max={v[-1]:.1f} ms errors={bad[k]}')
