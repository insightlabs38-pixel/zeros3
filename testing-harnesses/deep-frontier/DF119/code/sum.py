#!/usr/bin/env python3
"""Summarise DF119 lab JSONL: median [min..max] wall/cpu, median bytes per family/step/arm."""
import json, sys, statistics as st
from collections import defaultdict
rows = [json.loads(l) for f in sys.argv[1:] for l in open(f) if l.startswith('{')]
g = defaultdict(list)
for r in rows:
    # ab.sh rotation: arm = (base, new, newbase, base)[(slot+round) % 4]
    arm = ('base', 'new', 'new+base', 'base')[(r['slot'] + r['round']) % 4] if 'slot' in r else r['arm']
    key = (r['family'] or 'go', r['step'], arm)
    g[key].append(r)
def fm(v): return '%.3f[%.3f..%.3f]' % (st.median(v), min(v), max(v))
steps = ['B0','B1quiet','B2','B3','B4','V4','RR4','RL4','REL','Vb4']
print('family step arm n wall_s cpu_s rchar_MB write_MB get_MB alloc_all_MB linked_MB')
for fam in ('go','py'):
    for s in steps:
        for arm in ('base','new','new+base'):
            v = g.get((fam,s,arm))
            if not v: continue
            rep = [x.get('rep',{}) for x in v]
            print(fam, s, arm, len(v), fm([x['wall_s'] for x in v]), fm([x['cpu_s'] for x in v]),
                  '%.1f' % (st.median([x['rchar'] for x in v])/1e6), '%.1f' % (st.median([x['write_bytes'] for x in v])/1e6),
                  '%.1f' % (st.median([x['get_bytes'] for x in v])/1e6),
                  '%.1f' % (st.median([r.get('all_artifacts_alloc',0) for r in rep])/1e6),
                  '%.1f' % (st.median([r.get('linked_bytes',0) for r in rep])/1e6))
