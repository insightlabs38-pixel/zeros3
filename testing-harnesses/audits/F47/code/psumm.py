#!/usr/bin/env python3
import json, sys
from collections import defaultdict
for f in sys.argv[1:]:
    rows = [json.loads(l) for l in open(f) if l.startswith('{')]
    lab = rows[0].get('label')
    print(f'## {lab}')
    for r in rows:
        if r.get('exp') == 'repair-order':
            print(f"repair-order {r['policy']}: exposure {r['mean_exposed_root_share_x_bytes']} (max {r['max']})")
        elif 'fail_sets' in r:
            rnd = ''
            key = f"n{r['n']} k{r['k']} m{r['m']} " + (f"f{r['f']}" if 'f' in r else f"racks{r['f_racks']}")
            print(f"{key} {r['policy']:12s} budget {r['budget']:.3f} sets_losing {r['sets_losing_roots']}/{r['fail_sets']} mean_roots {r['mean_roots_lost']} max {r['max_roots_lost']} bytes {r['mean_bytes_lost_share']}")
