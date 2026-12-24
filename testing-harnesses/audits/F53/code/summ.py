#!/usr/bin/env python3
"""Medians (and all values) of a receipt file, grouped by its cell/state and arm. usage: summ.py FILE..."""
import json, sys, collections, statistics as st
for fn in sys.argv[1:]:
    d = collections.defaultdict(list)
    for l in open(fn):
        x = json.loads(l)
        d[(x.get('cell', x.get('state')), x['arm'])].append(x)
    print('==', fn)
    for k in sorted(d):
        v = d[k]
        f = lambda key: round(st.median([r[key] for r in v]), 3) if key in v[0] else None
        print(k, 'n', len(v), 'wall', f('wall_s'), 'cpu', f('cpu_s'), 'rss', f('maxrss_mb'), 'dev_mb', f('device_mb_self'),
              'cache+', f('cache_growth_mb'), 'walls', [r['wall_s'] for r in v])
