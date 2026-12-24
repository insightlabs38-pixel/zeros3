#!/usr/bin/env python3
"""Summary of e2_capture.py output: per arm, medians over rounds of per-group sums: app steps (s01..), fork (f..),
dense control (d..); added = store bytes the steps added (unsettled)."""
import json, statistics, sys
rows = [json.loads(l) for l in open(sys.argv[1])]
groups = {'app': lambda s: s.startswith('s') and s != 's00', 'fork': lambda s: s.startswith('f'), 'dense': lambda s: s.startswith('d')}
arms = {}
for r in rows:
    if 'step' in r and 'wall' in r:
        arms.setdefault(r['arm'], {}).setdefault(r['round'], []).append(r)
print('| arm | rounds | app steps: wall s / CPU s / MB added | fork | dense | whole read s | settled MB | exact |')
print('|---|---|---|---|---|---|---|---|')
for name, rs in arms.items():
    cells = []
    for g, f in groups.items():
        m = lambda k: statistics.median(sum(x[k] for x in v if f(x['step'])) for v in rs.values())
        cells.append(f"{m('wall'):.1f} / {m('cpu'):.1f} / {m('added')/1e6:.1f}")
    fin = [r for r in rows if r.get('what') == 'final' and r['arm'] == name]
    fin = fin[0] if fin else {}
    print(f"| {name} | {len(rs)} | " + ' | '.join(cells) + f" | {fin.get('whole_read_wall','')} | {fin.get('settled_bytes',0)/1e6:.0f} | {fin.get('exact_all','')} |")
for r in rows:
    if r.get('arm') == 'conventional':
        print('conventional: raw copies %.0f MB, qcow2 chain %.0f MB (overlays %.1f MB)' % (r['raw_copies_allocated']/1e6, r['qcow2_chain']/1e6, r['overlays_only']/1e6))
# per-step added, round 1
steps = {}
for r in rows:
    if r.get('round') == 1 and 'added' in r:
        steps.setdefault(r['step'], {})[r['arm']] = round(r['added'] / 1e6, 2)
print('per step MB added (round 1):')
for k, v in steps.items():
    print(' ', k, v)
