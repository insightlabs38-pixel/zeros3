"""Paired medians. Initial call precedes 36 timed passes for each operation."""
from collections import defaultdict
from statistics import median
import sys
rows=defaultdict(list)
for line in open(sys.argv[1]):
    if not line.startswith(('access=','arm=')):continue
    v=dict(p.split('=',1) for p in line.split() if '=' in p)
    if 'arm' in v:arm=v
    if 'initialUS' in v:first=v['initialUS']
    if 'passes' in v:
        v['first']=first
        rows[arm['set'],v['access'],arm['arm']].append(v)
keys='requests bytes first MBs p50 p95 worst cpuUSop heapBop rssKiB preads spanHits kept evicted endCharge'.split()
print('set workload arm runs',*keys)
for k,vs in sorted(rows.items()):
    print(*k,len(vs),*(f"{median(float(v[f]) for v in vs):.1f}" for f in keys))
