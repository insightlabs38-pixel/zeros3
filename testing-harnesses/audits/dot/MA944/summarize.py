from pathlib import Path
from collections import defaultdict
from statistics import median
p=Path(__file__).parent
m=defaultdict(dict)
for l in (p/'raw/matrix.log').read_text().splitlines():
 if 'MA944 target=' not in l:continue
 q=dict(x.split('=',1) for x in l.split('MA944 ',1)[1].split())
 m[int(q['target']),q['lane']][int(q['round']),int(q['arm'])]=q
assert len(m)==12
for k,v in sorted(m.items()):
 assert len(v)==28
 base=[int(v[r,0]['bytes']) for r in range(7)]
 out=[]
 for a in range(1,4):
  n=[int(v[r,a]['bytes']) for r in range(7)]
  ratios=[round(median(int(v[r,a][q])/int(v[r,0][q]) for r in range(7) if int(v[r,0][q])),3) if any(int(v[r,0][q]) for r in range(7)) else None for q in ('cpu','wall','B')]
  out.append((int(median(n)),ratios))
 print(k,'base canonical asked batch',int(median(base)),'candidate asks and CPU/Wall/B',out)
