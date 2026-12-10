from pathlib import Path
from collections import defaultdict
from statistics import median
p=Path(__file__).parent
m=defaultdict(dict)
for ln in (p/'raw/matrix.log').read_text().splitlines():
 if 'MA914 fixture=' not in ln:continue
 q=dict(s.split('=',1) for s in ln.split('MA914 ',1)[1].split())
 m[q['fixture'],q['lane'],q['cold']][int(q['round']),int(q['arm'])]=q
assert len(m)==23,(len(m),list(m))
for k,v in sorted(m.items()):
 assert len(v)==20
 arms=[]
 for arm in range(1,4):
  arms.append(tuple(round(median(int(v[i,arm][j])/int(v[i,0][j]) for i in range(5)),3) for j in ('cpu','wall','B','N')))
 print(*k,'builds/allocations',[(v[0,i]['ix'],v[0,i]['N']) for i in range(4)],'ratios 1/2/3',arms)
