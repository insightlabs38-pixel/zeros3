"""Medians of run statistics, endpoint CPU and process high water include the client."""
from collections import defaultdict
from statistics import median
import sys
rows=defaultdict(list)
for line in open(sys.argv[1]):
    rec=dict(k.split('=',1) for k in line.split() if '=' in k)
    if line.startswith('arm='):
        arm=rec['arm']
        side={}
    if line.startswith('side='):
        side=dict(sideN=rec['n'],side95=rec['p95'])
    if line.startswith('upload='):
        rows[rec['mode'],rec['upload'],arm].append({**rec,**side})
fields='MBs cpuUSop p50 p95 p99 heapBop allocOp rssKiB diskR diskW writes sideN side95'.split()
print('mode cell arm runs',*fields)
for k,vs in sorted(rows.items()):
    print(*k,len(vs),*(f"{median(float(v[f]) for v in vs):.1f}" if all(f in v for v in vs) else '-' for f in fields))
