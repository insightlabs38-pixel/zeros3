"""Summarize short side transfers. A slow final read can finish beyond the primary interval."""
from collections import defaultdict
from statistics import median
import sys
rows=defaultdict(list)
for line in open(sys.argv[1]):
    vals=dict(p.split('=',1) for p in line.split() if '=' in p)
    if line.startswith('arm='):
        group,arm=vals['set'],vals['arm']
        sides=[]
    if line.startswith('side='):
        sides.append(vals)
    if line.startswith('case='):
        for s in sides:
            rows[group,vals['case'],s['side'],arm].append(s)
        sides=[]
fields='n rps p50 p95 p99 max'.split()
print('set primary side arm runs',*fields)
for k,vs in sorted(rows.items()):
    print(*k,len(vs),*(f"{median(float(v[f]) for v in vs):.1f}" for f in fields))
