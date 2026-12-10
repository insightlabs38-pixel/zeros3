from pathlib import Path
from collections import defaultdict
from statistics import median
p=Path(__file__).parent
rows=defaultdict(dict)
for l in (p/'raw/matrix.log').read_text().splitlines():
 if 'MA936 shape=' not in l:continue
 d=dict(x.split('=',1) for x in l.split('MA936 ',1)[1].split())
 rows[d['shape'],d['layout']][int(d['round']),int(d['arm'])]=d
assert len(rows)==8
for k,v in sorted(rows.items()):
 assert len(v)==20
 print(*k,'baseline reads',median(int(v[r,0]['reads']) for r in range(5)))
 for a in (1,2,3):
  out=[]
  for d in ('reads','runs','stored','touched','cpu','wall','B','N'):
   vals=[int(v[r,0][d]) for r in range(5)]
   n=[int(v[r,a][d]) for r in range(5)]
   out.append(round(median(x/y for x,y in zip(n,vals) if y),3) if sum(vals) else None)
  print('arm',a,'IO/Runs/Stored/PackTouches/CPU/Wall/B/N',out,'reads',median(int(v[r,a]['reads']) for r in range(5)))
