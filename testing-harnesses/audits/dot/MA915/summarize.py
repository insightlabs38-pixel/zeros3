from pathlib import Path
from collections import defaultdict
from statistics import median
p=Path(__file__).parent
m=defaultdict(dict)
for ln in (p/'raw/matrix.log').read_text().splitlines():
 if 'MA915 fixture=' not in ln:continue
 q=dict(s.split('=',1) for s in ln.split('MA915 ',1)[1].split())
 m[q['fixture'],q['lane'],q['cold']][int(q['round']),int(q['arm'])]=q
for k,v in sorted(m.items()):
 assert len(v)==14
 a=[(int(v[0,i]['walked']),int(v[0,i]['jumps'])) for i in range(2)]
 ratios=tuple(round(median(int(v[j,1][s])/int(v[j,0][s]) for j in range(7)),3) for s in ('cpu','wall','B','N'))
 wins=sum(int(v[j,1]['cpu'])<int(v[j,0]['cpu']) for j in range(7))
 print(*k,'walk/jumps',a,'ratios',ratios,'cpuWins',wins)
print('cells',len(m),'signed measured',len(m)*14*8)
