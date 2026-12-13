#!/usr/bin/env python3
"""Pareto surfaces per (mix, background, regime): arms scored on read p99 (lower), background progress
(higher: maint MiB/s, or 1/seconds for opt slice and deep verify) and peak live heap (lower). Medians over seeds.
Writes markdown to stdout; '*' marks arms no other arm beats on all three."""
import json, sys
rows = []
for mix, f in (('W', 'cells_training.jsonl'), ('H', 'cells_heldout.jsonl')):
    for l in open('/home/user/f31/stage/raw/' + f):
        r = json.loads(l); r['mix'] = mix; rows.append(r)
cells = {}
for r in rows:
    if r['bg'] == 'none' or r['prog'] is None: continue
    cells.setdefault((r['mix'], r['bg'], r['reg']), []).append(r)
def score(r):
    p = r['prog'] if r['bg'] == 'maint' else 1 / r['prog']
    return (r['rp99'], -p, r['live'])
print('| mix | bg | regime | arm | read p99 ms | progress | live MiB | CPU-s | drops |')
print('|---|---|---|---|---|---|---|---|---|')
for k in sorted(cells):
    rs = cells[k]
    if len(rs) < 2: continue
    for r in sorted(rs, key=lambda r: r['rp99']):
        s = score(r)
        dom = any(all(a <= b for a, b in zip(score(o), s)) and score(o) != s for o in rs if o is not r)
        prog = ('%s MiB/s' % r['prog']) if r['bg'] == 'maint' else ('%s s' % r['prog'])
        print('| %s | %s | %s | %s%s | %s | %s | %s | %s | %s |' % (k[0], k[1], k[2], r['arm'], '' if dom else ' *', r['rp99'], prog, r['live'], r['cpu'], r['drops']))
