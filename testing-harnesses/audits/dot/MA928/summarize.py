from pathlib import Path
from collections import defaultdict
from statistics import median
m=defaultdict(dict)
for l in (Path(__file__).parent/'raw/matrix.log').read_text().splitlines():
 if 'MA928 shape=' not in l:continue
 q=dict(x.split('=',1) for x in l.split('MA928 ',1)[1].split())
 m[q['shape']][int(q['round']),int(q['arm'])]=q
assert len(m)==4
for k,v in sorted(m.items()):
 assert len(v)==28
 print(k,'pieces',v[0,0]['pieces'],'parts',v[0,0]['parts'],[(tuple(round(median(int(v[r,a][p])/int(v[r,0][p]) for r in range(7)),3) for p in ('cpu','wall','B','N')),sum(int(v[r,a]['cpu'])<int(v[r,0]['cpu']) for r in range(7))) for a in (1,2,3)])
