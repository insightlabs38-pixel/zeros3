from pathlib import Path
from collections import defaultdict
from statistics import median
p=Path(__file__).parent
m=defaultdict(dict)
for ln in (p/'raw/matrix.log').read_text().splitlines():
 if 'MA910 fixture=' not in ln:continue
 q=dict(s.split('=',1) for s in ln.split('MA910 ',1)[1].split())
 m[q['fixture'],q['lane'],q['cold']][int(q['round']),int(q['arm'])]=q
for k,v in sorted(m.items()):
 assert len(v)==20
 a=[(int(v[0,i]['walked']),int(v[0,i]['retained'])) for i in range(4)]
 ratios=[tuple(round(median(int(v[j,i][s])/int(v[j,0][s]) for j in range(5)),3) for s in ('cpu','wall','B','N')) for i in range(1,4)]
 print(*k,'walk/retained',a,'ratios',ratios)
print('cells',len(m),'signed measured',len(m)*20*8)
