"""Convert process cumulative window counters to cell deltas. Bytes are live cache charge at cell end."""
import re,sys
from collections import defaultdict
from statistics import median
rows=defaultdict(list)
for line in open(sys.argv[1]):
    if line.startswith("arm="):
        a=dict(k.split("=",1) for k in line.split() if "=" in k)
        old=[0]*4
    if line.startswith("cache="):
        d=dict(re.findall(r'(\w+):(\d+)',line))
        now=[int(d[key]) for key in ['SpanHits','SpanKept','Evictions','Corrupt']]
        v=[x-y for x,y in zip(now,old)]
        old=now
        v.append(int(d['Bytes'])/1048576)
    if line.startswith('case='):
        rows[a['set'],line.split()[0][5:],a['arm']].append(v)
print("set case arm runs spanHits blocksKept evictions corrupt endMiB")
for k,vs in sorted(rows.items()):
    print(*k,len(vs),*(f"{median(x):.2f}" for x in zip(*vs)))
