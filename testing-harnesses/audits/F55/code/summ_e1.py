#!/usr/bin/env python3
"""Summary of e1_releases.py output: per arm, medians over rounds of per-image sums (steps 1.. = later releases)."""
import json, statistics, sys
rows = [json.loads(l) for l in open(sys.argv[1])]
arms = {}
for r in rows:
    if 'what' in r or 'step' not in r or 'round' not in r: continue
    a = arms.setdefault(r['arm'], {})
    a.setdefault(r['round'], []).append(r)
print('| arm | rounds | first: wall s / CPU s / MB written | later (sum): wall s / CPU s / MB written | MB added (unsettled) | settled MB | exact |')
print('|---|---|---|---|---|---|---|')
for name, rs in arms.items():
    def med(f): return statistics.median(f(v) for v in rs.values())
    first = lambda k: med(lambda v: [x for x in v if x['step'] == 0][0][k])
    later = lambda k: med(lambda v: sum(x[k] for x in v if x['step'] > 0))
    settle = [r for r in rows if r.get('what') == 'settle' and r['arm'] == name]
    exact = all(x.get('exact', True) for v in rs.values() for x in v)
    added = statistics.median(sum(x['added'] for x in v) for v in rs.values())
    print(f"| {name} | {len(rs)} | {first('wall'):.2f} / {first('cpu'):.2f} / {first('written')/1e6:.0f} | {later('wall'):.2f} / {later('cpu'):.2f} / "
          f"{later('written')/1e6:.0f} | {added/1e6:.0f} | {settle[0]['store_bytes']/1e6:.0f} | {exact} |" if settle else '')
for r in rows:
    if r.get('what') == 'rebuild':
        print('rebuild', r['round'], r['step'], r['wall'], r['cpu'], r['exact'])
for r in rows:
    if r.get('recipe') and r['round'] == 1:
        print('recipe', r['step'], r['recipe']['bytes'], r['recipe']['literal_bytes'], r['recipe']['kept_clusters'], r['image_bytes'])
for r in rows:
    if r.get('what') == 'settle': print('settle', r['arm'], r['wall'], r['cpu'], r['store_bytes'])
obj = [r for r in rows if r.get('arm') == 'objects' and 'step' in r]
if obj:
    print('objects: MB added per image', [round(r['added'] / 1e6, 1) for r in obj], 'wall', [r['wall'] for r in obj],
          'server CPU', [r['server_cpu'] for r in obj])
