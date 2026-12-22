#!/usr/bin/env python3
"""POST-HOC table: per (store, damage) exact counts for frozen arms and post-hoc arms, with overheads."""
import json, glob
from collections import defaultdict
R = '/home/user/f47raw'
ov = {}
for f in ('prep-ho.jsonl', 'prep-posthoc.jsonl'):
    for l in open(f'{R}/{f}'):
        if l.startswith('{'):
            r = json.loads(l); ov[(r['store'].split('/')[-1], r['scheme'])] = r['overhead']
cell = defaultdict(list)
for f in glob.glob(f'{R}/trials-ho-*.jsonl') + glob.glob(f'{R}/trials-posthoc-*.jsonl'):
    if 'noremote' in f: continue
    for l in open(f):
        if l.startswith('{'):
            r = json.loads(l); cell[(r['store'].split('/')[-1], r['damage'], r['scheme'])].append(r)
arms = ['zspar1', 'L8m1', 'L8m2', 'L8m1s4', 'L2m1', 'L4m2', 'peer']
stores = sorted({k[0] for k in cell})
print('| store | damage | ' + ' | '.join(arms) + ' |'); print('|---|---|' + '---|' * len(arms))
for s in stores:
    print(f"| {s} | overhead | " + ' | '.join(str(round(ov[(s, a)], 2)) if (s, a) in ov else ('1.0' if a == 'peer' else '-') for a in arms) + ' |')
    for d in ('sec8', 'sec32', 'burst64', 'burst256', 'burst1024'):
        print(f"| {s} | {d} | " + ' | '.join((f"{sum(r['exact'] for r in cell[(s,d,a)])}/{len(cell[(s,d,a)])}" if cell[(s, d, a)] else '-') for a in arms) + ' |')
