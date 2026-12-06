#!/usr/bin/env python3
"""Validate each prefix independently against actual file reads and bytes."""
from collections import defaultdict
from pathlib import Path
import argparse
from replay75 import serial, simulate, traces
p=argparse.ArgumentParser()
p.add_argument('mode')
p.add_argument('paths',nargs='+')
a=p.parse_args()
groups=defaultdict(lambda:[0,0,0,0,0])
for (f,label,cycle,_), rr in traces(a.paths).items():
    x=groups[f,label,cycle]
    if not serial(rr):
        x[4]+=1
        continue
    x[0]+=1
    for i,r in enumerate(rr,1):
        o,b,*_=simulate(a.mode,rr[:i])
        x[1]+=1
        x[2]+=(o,b)!=(r['reads'],r['stored_bytes'])
    x[3]+=rr[-1]['stored_bytes']
print('mode\tsource\tcohort\tcycle\tcontexts\tphysical_calls\tmismatch\tbytes\texcluded')
for k,v in sorted(groups.items()):
    print(a.mode,*k,*v,sep='\t')
if not groups or any(g[2] or g[4] for g in groups.values()):
    raise SystemExit(1)
