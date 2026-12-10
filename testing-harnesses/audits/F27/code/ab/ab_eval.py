#!/usr/bin/env python3
"""F27 A/B evaluation (rules in raw/ab-prereg.md). Usage: ab_eval.py put.jsonl foot.jsonl"""
import json, sys, statistics as st
from collections import defaultdict
runs = defaultdict(list)
for l in open(sys.argv[1]):
    d = json.loads(l)
    c, r, a = d['label'].split('-')
    ph = [p for p in d['phases'] if p['phase'] not in ('stop', 'final')]
    ops = sum(p['ops'] for p in ph)
    wb = sum(p['disk']['SectorsW'] for p in ph) * 512
    wr = sum(p['disk']['Writes'] for p in ph)
    lat = [p for p in ph if p['ops'] and p['phase'].startswith('put')]
    p50 = st.mean(p['lat_ms']['p50'] for p in lat)
    p99 = st.mean(p['lat_ms']['p99'] for p in lat)
    wall = sum(p['wall_s'] for p in lat)
    stop = [p for p in d['phases'] if p['phase'] == 'stop'][0]['disk']['SectorsW'] * 512
    runs[(c, a)].append(dict(bpo=wb / ops, wpo=wr / ops, p50=p50, p99=p99, wall=wall, stop=stop))
foot = defaultdict(list)
for l in open(sys.argv[2]):
    d = json.loads(l)
    c, r, a = d['label'].split('-')
    s = d.get('stats') or {}
    foot[(c, a)].append(dict(du=d['du_bytes'], man=s.get('manifest_file_bytes'), jr=s.get('journal_file_bytes'),
                             obj=s.get('version_count'), dead=s.get('packed_dead_bytes'), act=s.get('actual_store_file_bytes')))
med = lambda xs: st.median(xs)
arms = ['split', 'txn', 'j2', 'loose']
cohorts = ['c1', 'c16', 'v4', 'big']
M = {}
print('cohort arm n | dev B/op (x split) | dev writes/op (x) | p50 ms (x) | p99 ms | put wall s | stop B | du B (x)')
for c in cohorts:
    for a in arms:
        rs = runs.get((c, a), [])
        if not rs:
            continue
        m = {k: med([x[k] for x in rs]) for k in rs[0]}
        m['du'] = med([x['du'] for x in foot[(c, a)]])
        m['rng_bpo'] = (min(x['bpo'] for x in rs), max(x['bpo'] for x in rs))
        m['rng_p50'] = (min(x['p50'] for x in rs), max(x['p50'] for x in rs))
        M[(c, a)] = m
        b = M[(c, 'split')]
        print(f"{c:4} {a:5} {len(rs)} | {m['bpo']:9.0f} ({m['bpo']/b['bpo']:.3f}) [{m['rng_bpo'][0]:.0f}-{m['rng_bpo'][1]:.0f}]"
              f" | {m['wpo']:6.2f} ({m['wpo']/b['wpo']:.3f}) | {m['p50']:.3f} ({m['p50']/b['p50']:.3f}) [{m['rng_p50'][0]:.3f}-{m['rng_p50'][1]:.3f}]"
              f" | {m['p99']:.3f} | {m['wall']:.2f} | {m['stop']:.0f} | {m['du']:.0f} ({m['du']/b['du']:.3f})")
print()
for c in ['c1', 'c16']:
    if (c, 'txn') in M:
        x = M[(c, 'txn')]['bpo'] / M[(c, 'split')]['bpo']
        print(f"T1 {c}: txn/split device bytes {x:.3f} -> {'PASS' if x <= 0.85 else 'FAIL'} (<=0.85)")
for a in ['txn', 'j2', 'loose']:
    wins = []
    for c in cohorts:
        if (c, a) not in M:
            continue
        m, b = M[(c, a)], M[(c, 'split')]
        if m['bpo'] < b['bpo']: wins.append(f"{c} bytes {m['bpo']/b['bpo']:.3f}")
        if m['wpo'] < b['wpo']: wins.append(f"{c} writes {m['wpo']/b['wpo']:.3f}")
        if m['p50'] < 0.97 * b['p50']: wins.append(f"{c} p50 {m['p50']/b['p50']:.3f}")
    print(f"D1 {a}: {'DOMINATED by split' if not wins else 'distinct regime; wins: ' + ', '.join(wins)}")
print()
print('footprint per object (median of runs): manifest B/obj, journal B/obj, packed dead B, actual store B')
for c in cohorts:
    for a in arms:
        f = foot.get((c, a))
        if not f or not f[0]['obj']:
            continue
        g = lambda k: med([x[k] for x in f if x[k] is not None]) if any(x[k] is not None for x in f) else float('nan')
        print(f"{c:4} {a:5} man {g('man')/g('obj'):.0f} jr {g('jr')/g('obj'):.0f} dead {g('dead'):.0f} actual {g('act'):.0f} du {g('du'):.0f}")
