"""Scheduled-to-completion delay for the served prefix. Always inspect outstanding too."""
from collections import defaultdict
from statistics import median
import sys
rows=defaultdict(list)
for line in open(sys.argv[1]):
    vals=dict(p.split('=',1) for p in line.split() if '=' in p)
    if line.startswith('arm='):
        group,arm=vals['set'],vals['arm']
        sides=[]
    if line.startswith('paced='):
        sides.append(vals)
    if line.startswith('case='):
        for s in sides:
            rows[group,vals['case'],s['paced'],arm].append(s)
        sides=[]
fields='periodUS scheduled completed outstanding p50 p95 p99 max'.split()
print('set primary side arm runs',*fields)
for k,vs in sorted(rows.items()):
    print(*k,len(vs),*(f"{median(float(v[f]) for v in vs):.1f}" for f in fields))
