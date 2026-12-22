#!/usr/bin/env python3
"""Score the frozen hypotheses H1-H4 from prep and trial rows (held-out)."""
import json, sys, statistics, glob
from collections import defaultdict
R = '/home/user/f47raw'
prep = [json.loads(l) for l in open(f'{R}/prep-ho.jsonl') if l.startswith('{')]
ov = {}
for r in prep:
    ov[(r['store'].split('/')[-1], r['scheme'])] = r['overhead']
rows = []
for f in glob.glob(f'{R}/trials-ho-*.jsonl'):
    if 'noremote' in f:
        continue
    rows += [json.loads(l) for l in open(f) if l.startswith('{')]
cell = defaultdict(list)
for r in rows:
    cell[(r['store'].split('/')[-1], r['damage'], r['scheme'])].append(r)
stores = sorted({k[0] for k in cell})
print('H1 overhead (L8m1 <= 0.13; zspar1 >= 0.20 where median pack < 8 MiB):')
for s in stores:
    print(f"  {s}: L8m1 {ov.get((s,'L8m1'))} L8m2 {ov.get((s,'L8m2'))} zspar1 {ov.get((s,'zspar1'))} D3k2m1 {ov.get((s,'D3k2m1'))} D4k2m2 {ov.get((s,'D4k2m2'))} D6k4m2 {ov.get((s,'D6k4m2'))}")
ex = lambda s, d, a: sum(1 for r in cell[(s, d, a)] if r['exact'])
n = lambda s, d, a: len(cell[(s, d, a)])
print('H2 exact counts (L8m1 >= zspar1 every cell; L8m2 >= L8m1 every cell; L8m2 5/5 on sec8, burst64, burst256):')
h2a = h2b = h2c = True
for s in stores:
    for d in ('sec8', 'sec32', 'burst64', 'burst256', 'burst1024'):
        if not n(s, d, 'L8m1'):
            continue
        z, a, b, w, p = ex(s, d, 'zspar1'), ex(s, d, 'L8m1'), ex(s, d, 'L8m2'), ex(s, d, 'L8m1s16384'), ex(s, d, 'peer')
        flag = ''
        if a < z: h2a = False; flag += ' L8m1<zspar1'
        if b < a: h2b = False; flag += ' L8m2<L8m1'
        if d in ('sec8', 'burst64', 'burst256') and b < n(s, d, 'L8m2'): h2c = False; flag += ' L8m2 not all'
        print(f"  {s:11s} {d:9s} zspar1 {z} L8m1 {a} L8m2 {b} whole-col {w} peer {p} /5{flag}")
print(f'  H2a {h2a} H2b {h2b} H2c {h2c}')
print('H3 helper bytes sec8, 64 KiB slices / whole column (<= 0.25):')
for s in stores:
    a = [r['rep'].get('helper_bytes_read', 0) for r in cell[(s, 'sec8', 'L8m1')]]
    w = [r['rep'].get('helper_bytes_read', 0) for r in cell[(s, 'sec8', 'L8m1s16384')]]
    if a and w:
        print(f"  {s}: {statistics.median(a)/1e6:.2f} / {statistics.median(w)/1e6:.2f} MB = {statistics.median(a)/max(1,statistics.median(w)):.2f}")
print('H4 domain arms exact in lose1 and loseall+dom:')
for s in stores:
    print('  ' + s + ': ' + ', '.join(f"{a} {d} {ex(s,d,a)}/{n(s,d,a)}" for d in ('lose1', 'loseall+dom') for a in ('D3k2m1', 'D4k2m2', 'D6k4m2', 'peer', 'L8m1', 'zspar1') if n(s, d, a)))
