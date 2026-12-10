from collections import defaultdict
from pathlib import Path
from statistics import median
m=defaultdict(dict)
for x in (Path(__file__).parent/'raw/matrix.log').read_text().splitlines():
 if 'MA885 name=' not in x:continue
 src={k:int(v) if v.isdecimal() else v for k,v in (p.split('=') for p in x.split('MA885 ',1)[1].split())}
 m[src['name']][src['r'],src['arm']]=src
assert len(m)==5
for k,v in m.items():
 assert len(v)==18 and len({p['rep'] for p in v.values()})==1
 z=v[0,1]
 print(k,*[(i,z[i]) for i in ("blocks","members","table")])
 for arm in (1,):
  print(arm,*[round(median(v[r,arm][i]/v[r,0][i] for r in range(9)),3) for i in ('cpu','wall','B','N')],
        'CPU wins',sum(v[r,arm]['cpu']<v[r,0]['cpu'] for r in range(9)))
