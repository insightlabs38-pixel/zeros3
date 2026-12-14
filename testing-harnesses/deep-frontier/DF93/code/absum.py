#!/usr/bin/env python3
# DF93 copy of DF89/code/absum.py keyed on op=
"""Median per (env, phase, arm) of wall/cpu/alloc from ab.sh output; prints cand/pin and pinAA/pin ratios."""
import re, sys, statistics as st
from collections import defaultdict
d = defaultdict(lambda: defaultdict(list))
for line in open(sys.argv[1]):
    m = dict(re.findall(r'(\w+)=(\[[^\]]*\]|\S+)', line))
    if 'cpu_ms' not in m: continue
    key = (m['env'], re.sub(r'snap\d+-', 'snapN-', m['op']))
    for f in ('wall_ms', 'cpu_ms', 'alloc_mb'):
        d[key][(m['arm'], f)].append(float(m[f]))
phases = sys.argv[2].split(',') if len(sys.argv) > 2 else None
for (env, ph), v in sorted(d.items()):
    if phases and not any(p in ph for p in phases): continue
    row = []
    for f in ('cpu_ms', 'wall_ms', 'alloc_mb'):
        p, c, a = (st.median(v[(x, f)]) if v[(x, f)] else float('nan') for x in ('pin', 'cand', 'pinAA'))
        row.append(f"{f} pin={p:.1f} cand={c:.1f} c/p={c/p if p else 0:.2f} AA/p={a/p if p else 0:.2f}")
    print(env, ph, '|', ' | '.join(row))
