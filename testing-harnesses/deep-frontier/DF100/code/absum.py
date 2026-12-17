#!/usr/bin/env python3
"""Medians per (env, phase, arm) of an ab.sh output; prints cand/pin and pinAA/pin ratios."""
import re, sys, statistics, collections
rows = collections.defaultdict(list)
for line in open(sys.argv[1]):
    m = re.match(r'DF100 round=\d+ arm=(\w+) env=\[(.*?)\] phase=(\S+) (.*)', line)
    if not m:
        continue
    arm, env, phase, rest = m.groups()
    kv = dict(x.split('=', 1) for x in rest.split() if '=' in x)
    rows[(env, phase, arm)].append(kv)
metrics = sys.argv[2].split(',') if len(sys.argv) > 2 else ['wall_ms', 'cpu_ms', 'alloc_mb']
keys = sorted({(e, p) for e, p, _ in rows})
for e, p in keys:
    out = []
    for met in metrics:
        med = {}
        for arm in ('pin', 'cand', 'pinAA'):
            vals = [float(r[met]) for r in rows.get((e, p, arm), []) if met in r]
            med[arm] = statistics.median(vals) if vals else float('nan')
        r = lambda a: med[a] / med['pin'] if med['pin'] else float('nan')
        out.append(f"{met} pin={med['pin']:.1f} cand={med['cand']:.1f} x{r('cand'):.2f} [AA x{r('pinAA'):.2f}]")
    print(f"{e:30s} {p:24s} " + ' | '.join(out))
