#!/usr/bin/env python3
"""Scores H2 and H3 (FROZEN.md) from the repair lab's JSON lines."""
import json, sys, statistics as S, collections
rows = [json.loads(l) for l in open(sys.argv[1])]
cells = collections.defaultdict(dict)  # (damage, rtt, rep) -> arm -> row
for r in rows:
    cells[(r['damage'], r['rtt_ms'], r['rep'])][r['arm']] = r
def cpu(r): return r['cpu_user_s'] + r['cpu_sys_s']
out = {}
for dmg in sorted({k[0] for k in cells}):
    for rtt in sorted({k[1] for k in cells if k[0] == dmg}):
        reps = [cells[k] for k in sorted(cells) if k[0] == dmg and k[1] == rtt]
        def ratios(arm, f, base='incumbent'):
            return [f(c[arm]) / f(c[base]) for c in reps if arm in c and base in c and f(c[base]) > 0]
        wall = lambda r: r['wall_ms']
        ttfr = lambda r: r.get('ttfr_ms') or float('nan')
        d = {'reps': len(reps),
             'incumbent_wall_ms_median': S.median(c['incumbent']['wall_ms'] for c in reps if 'incumbent' in c),
             'gate_all_ok': all(c[a].get('gate_verify_ok', True) and c[a].get('gate_bad_objects', 0) == 0 and not c[a].get('error') for c in reps for a in c if a != 'probe')}
        for arm in ('incumbent-aa', 'scoped', 'scoped-full', 'scoped-demand'):
            if any(arm in c for c in reps):
                d[arm] = {'wall_ratio': ratios(arm, wall), 'cpu_ratio': ratios(arm, cpu), 'ttfr_ratio': ratios(arm, ttfr),
                          'wall_ms_median': S.median(c[arm]['wall_ms'] for c in reps if arm in c)}
        if any('probe' in c for c in reps):
            fr = [(c['probe']['findings_ms'] + c['probe']['deep_verify_ms']) / c['incumbent']['wall_ms'] for c in reps if 'probe' in c and 'incumbent' in c]
            d['probe_scan_share_of_incumbent'] = fr
        out[f'{dmg} rtt={rtt}'] = d
print(json.dumps(out, indent=1))
# verdicts
v = {}
def med(x): return S.median(x) if x else float('nan')
def h3(cell):
    c = out[cell]; aa = c.get('incumbent-aa', {}).get('wall_ratio', [])
    lo = min(aa) - 0.10 if aa else float('nan')
    s, sd, sf = c['scoped'], c['scoped-demand'], c['scoped-full']
    return {'scoped_wall': med(s['wall_ratio']) <= 0.5, 'scoped_cpu': med(s['cpu_ratio']) <= 0.5,
            'demand_ttfr': med(sd['ttfr_ratio']) <= 0.5, 'full_wall_below': med(sf['wall_ratio']) < 1,
            'outside_aa_noise': all(x < lo for x in s['wall_ratio']), 'gate': c['gate_all_ok']}
for cell in out:
    if 'scoped' in out[cell]:
        v['H3 ' + cell] = h3(cell)
p1 = [k for k in out if k.startswith('packs:4 rtt=1')]
if p1 and 'probe_scan_share_of_incumbent' in out[p1[0]]:
    v['H2 scan share >= 0.6'] = med(out[p1[0]]['probe_scan_share_of_incumbent']) >= 0.6
    r0 = out.get('packs:4 rtt=0', {}).get('incumbent_wall_ms_median'); r10 = out.get('packs:4 rtt=10', {}).get('incumbent_wall_ms_median')
    if r0 and r10:
        v['H2 rtt 0->10 rise < 25%'] = (r10 / r0 - 1) < 0.25
        v['H2 rtt rise'] = r10 / r0 - 1
print(json.dumps(v, indent=1))
