from pathlib import Path
from collections import defaultdict
from statistics import median
m=defaultdict(dict)
for l in (Path(__file__).parent/'raw/matrix.log').read_text().splitlines():
 if 'MA918 limit=' not in l:continue
 a=dict(q.split('=',1) for q in l.split('MA918 ',1)[1].split())
 m[int(a['limit']),a['mixed']][int(a['round']),int(a['arm'])]={k:int(v) for k,v in a.items() if k!='mixed'}
assert len(m)==4
for k,v in sorted(m.items()):
 assert len(v)==20
 print(k)
 for j in range(4):
  keys='entries reported charged owned index'.split()
  out=[median(v[r,j][p] for r in range(5)) for p in keys]
  original='bodyp95 tailp95'.split()
  ratios=[round(median(v[r,j][p]/v[r,0][p] for r in range(5)),3) if v[0,0][p] else None for p in original]
  print('arm',j,dict(zip(keys,out)),'lower bound total',out[-2]+out[-1],'paired tail ratios',ratios)
