"""Per-process counter deltas. Rows are medians across arms at the same point."""
import re,sys
from collections import defaultdict
from statistics import median
rows=defaultdict(list)
keys='First Misses Hits Waits Admits Evictions'.split()
for line in open(sys.argv[1]):
    if line.startswith('arm='):
        a=dict(v.split('=',1) for v in line.split())
        old=defaultdict(int)
    if line.startswith('programs='):
        d={k:int(v) for k,v in re.findall(r'(\w+):(\d+)',line)}
        r=[d[k]-old[k] for k in keys]+[d['Bytes']/1048576]
        old=d
    if line.startswith('case='):
        rows[a['set'],line.split()[0][5:],a['arm']].append(r)
print('set case arm runs',*keys,'endMiB')
for k,vs in sorted(rows.items()):
    print(*k,len(vs),*(f"{median(x):.2f}" for x in zip(*vs)))
