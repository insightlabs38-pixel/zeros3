from pathlib import Path
from statistics import median
from collections import defaultdict
import sys
g=defaultdict(dict)
for l in Path(sys.argv[1]).read_text().splitlines():
 if 'MA2349 row ' not in l:continue
 d=dict(x.split('=',1) for x in l.partition('MA2349 row ')[2].split())
 k=d['fixture']
 r,m=int(d['rep']),int(d['mode'])
 assert (r,m) not in g[k] and d['rounds']=='4'
 g[k][r,m]=d
assert set(g)=={'sparse-cold','broad-cold','shared-cold'}
for k,rs in sorted(g.items()):
 assert set(rs)=={(r,m) for r in range(7) for m in range(5)}
 for f in ('hot-and-cold','cold','packs','objects','bundles'):
  assert len({d[f] for d in rs.values()})==1,f
 print(k,*(rs[0,0][f] for f in ('cold','packs','objects','bundles')))
 for m in (2,1,3,4):
  vals=[]
  for f in ('cpu','alloc','allocs'):
   row=lambda arm:[int(rs[r,arm][f]) for r in range(7)]
   a=row(m)
   vals.append(f+'='+ '/'.join(f'{median(v/w for v,w in zip(a,row(b))):.3f}' for b in (0,2)))
  print(' arm',m,*vals)
