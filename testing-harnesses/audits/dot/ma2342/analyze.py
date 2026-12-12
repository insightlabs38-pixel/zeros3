from pathlib import Path
from statistics import median
from collections import defaultdict
import sys
g=defaultdict(dict)
for l in Path(sys.argv[1]).read_text().splitlines():
 if 'MA2342 row ' not in l:continue
 v=dict(x.split('=',1) for x in l.partition('MA2342 row ')[2].split())
 k=v['source'],int(v['fixture']),int(v['align'])
 r,m=int(v['rep']),int(v['mode'])
 assert (r,m) not in g[k]
 g[k][r,m]=v
assert {k[0] for k in g}=={'nginx-1.28.3.tar.gz','zstd-1.5.7.tar.gz','synthetic-raw'}
for k,rows in sorted(g.items()):
 assert set(rows)=={(r,m) for r in range(7) for m in (0,2,3,4)}
 for f in ('tables','dicts','raw','output','rounds'):
  assert len({v[f] for v in rows.values()})==1,f
 v=rows[0,0]
 print(*k,*(f'{n}={v[n]}' for n in ('tables','dicts','raw','output','calls','read')))
 for mode in (2,3,4):
  stats=[]
  for name in ('cpu','alloc','allocs','calls','read'):
   values=lambda m:[int(rows[r,m][name]) for r in range(7)]
   a=values(mode)
   stats.append(name+'='+'/'.join(f'{median(u/w for u,w in zip(a,values(m)) if w>0):.3f}' for m in (0,2)))
  print(' arm',mode,*stats)
