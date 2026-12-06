from collections import defaultdict
from statistics import median
import sys
p=defaultdict(dict)
for row in open(sys.argv[1]):
 if not row.startswith('LR142 '): continue
 d=dict(x.split('=') for x in row.split()[1:])
 c=(d['lane'], int(d['budget'])>>20, int(d['rttms']))
 p[c].setdefault(int(d['rep']),{})[int(d['policy'])]=tuple(int(d[x]) for x in ('reads','gets','bytes','prefetch','prefpages','evictions','elapsed','p95'))
assert len(p)==32 and all(len(v)==5 and all(len(w)==3 for w in v.values()) for v in p.values())
print('lane\tbudgetMiB\trttms\tpolicy\tgets\tbytes\treserve\tpages\tevictions\twall_ms\tp95_ms\tpairedWall\tpairedP95')
for (lane,mem,rtt),v in sorted(p.items()):
 for arm in range(3):
  m=[median(a[arm][i] for a in v.values()) for i in range(8)]
  med=lambda i: median(a[arm][i]/a[0][i] for a in v.values())
  print(lane,mem,rtt,arm,*m[1:6],*[round(x/1e6,3) for x in m[6:]],round(med(6),3),round(med(7),3),sep='\t')
print('receipts',sum(vals[0] for v in p.values() for arms in v.values() for vals in arms.values()),file=sys.stderr)
