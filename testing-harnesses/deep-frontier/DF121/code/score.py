#!/usr/bin/env python3
"""Score held-out lifecycle rows (ab.sh): median wall per arm and phase, cand/pin and A/A ratios, requests
per key, metadata bytes per key, and whether every arm left the same state digest."""
import re, sys, statistics, collections
PH = ('fork', 'restore-s1', 'restore-s1-rerun', 'fork-via-snapshot', 'fork-delete-prune', 'reopen')
for path in sys.argv[1:]:
    rows = [dict(re.findall(r'(\w+)=(\S+)', l)) for l in open(path)]
    by = collections.defaultdict(list)
    for r in rows:
        by[(r['phase'], r['arm'])].append(r)
    print(path.split('/')[-1])
    for ph in PH:
        if (ph, 'pin') not in by:
            continue
        med = {a: statistics.median(float(r['wall_ms']) for r in by[(ph, a)]) for a in ('pin', 'pinAA', 'cand')}
        rng = {a: (min(float(r['wall_ms']) for r in by[(ph, a)]), max(float(r['wall_ms']) for r in by[(ph, a)])) for a in med}
        states = {r.get('state') for a in med for r in by[(ph, a)]}
        rq = {a: by[(ph, a)][0].get('reqs_per_key', '-') for a in ('pin', 'cand')}
        db = {a: by[(ph, a)][0].get('dbytes', '-') for a in ('pin', 'cand')}
        print(f"  {ph:18s} pin {med['pin']:9.1f} [{rng['pin'][0]:.1f}..{rng['pin'][1]:.1f}] ms  cand {med['cand']:8.1f} "
              f"[{rng['cand'][0]:.1f}..{rng['cand'][1]:.1f}] ms  cand/pin {med['cand']/med['pin']:.3f}  A/A {med['pinAA']/med['pin']:.2f}  "
              f"req/key {rq['pin']}->{rq['cand']}  dbytes {db['pin']}->{db['cand']}  same-state {len(states) == 1}")
