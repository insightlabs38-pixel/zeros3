"""Medians at each quiescent checkpoint over matched runs. All sizes in MiB."""
from collections import defaultdict
from statistics import median
import sys
rows=defaultdict(list)
for line in open(sys.argv[1]):
    v=dict(p.split('=',1) for p in line.split() if '=' in p)
    if line.startswith('arm='):
        arm=v['arm']
        i=0
    elif line.startswith('phase='):
        rows[i,v['phase'],v['stage'],arm].append(v)
        i+=1
fields='rssKiB anonKiB heapAllocB heapB idleB releasedB'.split()
print('index case point arm samples rss anon heapAlloc heapInuse heapIdle heapReleased')
for k,group in sorted(rows.items()):
    print(*k,len(group),*(f"{median(int(r[f]) for r in group)/(1024 if f.endswith('KiB') else 1048576):.2f}" for f in fields))
