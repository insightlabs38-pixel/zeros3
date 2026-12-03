#!/usr/bin/env python3
"""summarize.py COLD.txt LANES.jsonl A B: cold allocation (after cold recode, no plan cache) of lane B
against lane A per family and profile, with lane walls (optimize seconds) from LANES.jsonl rows that have
a "wall" field (the B6 marker rows). Example: summarize.py raw/cold-near-holdout.txt raw/lanes-near-holdout.jsonl nn def"""
import json, re, sys
from collections import defaultdict

cold, lanes, a, b = sys.argv[1:5]
c = defaultdict(dict)
for line in open(cold):
    m = re.match(r'(\S+)/(\S+) cold_alloc=(\d+) bodies=(\d+) verify=(\S+)', line)
    if m:
        c[m[1]][m[2]] = (int(m[3]), m[5])
w = defaultdict(dict)
for line in open(lanes):
    r = json.loads(line)
    if 'wall' in r and r.get('wall') is not None:
        w[r['family']][r['lane']] = r['wall']
tot = defaultdict(lambda: [0, 0])
print(f"{'family':12} {'profile':8} {a+' MB':>10} {b+' MB':>10} {'change':>8} {'wall '+a:>8} {'wall '+b:>8} verify")
for f, d in c.items():
    for prof in ('archive', 'mixed'):
        ka, kb = f'{a}-{prof}', f'{b}-{prof}'
        if ka not in d or kb not in d:
            continue
        x, y = d[ka][0], d[kb][0]
        tot[prof][0] += x
        tot[prof][1] += y
        wa, wb = w[f].get(ka), w[f].get(kb)
        print(f"{f:12} {prof:8} {x/1e6:10.3f} {y/1e6:10.3f} {100*(y/x-1):+7.2f}% {wa or 0:8.1f} {wb or 0:8.1f} {d[ka][1]},{d[kb][1]}")
for prof, (x, y) in tot.items():
    print(f"{'total':12} {prof:8} {x/1e6:10.3f} {y/1e6:10.3f} {100*(y/x-1):+7.2f}%")
wa = sum(v for f in w.values() for k, v in f.items() if k.startswith(a + '-'))
wb = sum(v for f in w.values() for k, v in f.items() if k.startswith(b + '-'))
if wa:
    print(f"optimize wall, all lanes: {a} {wa:.1f} s, {b} {wb:.1f} s ({wb/wa:.3f}x)")
