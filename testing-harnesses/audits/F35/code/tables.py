#!/usr/bin/env python3
"""Markdown tables from compare_{screen,confirm,heldout}.json (compare.py output)."""
import json, sys, os, statistics as st
D = sys.argv[1]
for mode in ['screen', 'confirm', 'heldout']:
    p = os.path.join(D, f'compare_{mode}.json')
    if not os.path.exists(p): continue
    j = json.load(open(p))
    print(f'\n### {mode}\n')
    print('| cell/arm | primary: median delta [pairs] (band), B -> arm | mechanism (median delta) | guardrail breaches | Pareto (non-primary p99 beyond band) | decision |')
    print('|---|---|---|---|---|---|')
    for k, v in j.items():
        pr = '; '.join(f"{n} {x['median']:+.0%} [{', '.join(f'{d:+.0%}' for d in x['deltas'])}] ({x['band']:.0%}), {st.median(x['base']):.1f}->{st.median(x['arm']):.1f}" for n, x in v['primary'].items())
        me = ', '.join(f'{n} {x:+.0%}' for n, x in v['mech'].items() if n in ('sched_gt1ms', 'fsync_per_put', 'cpu_s_per_gib', 'root_commit', 'maint_progress'))
        dec = ('promote' if v['promote'] else 'no') if mode == 'screen' else ('WIN' if v['promote'] else 'no win')
        print(f"| {k} | {pr} | {me} | {'; '.join(sorted(set(v['guard']))) or '-'} | {'; '.join(sorted(set(v['pareto']))) or '-'} | {dec} |")
