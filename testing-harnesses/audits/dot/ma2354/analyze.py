from pathlib import Path
from statistics import median
from collections import defaultdict
import sys
g=defaultdict(dict)
for p in sys.argv[1:]:
 for l in Path(p).read_text().splitlines():
  if 'MA2354 row ' not in l:continue
  d=dict(x.split('=') for x in l.split('MA2354 row ')[1].split())
  k=(d['fixture'],d['limited'])
  pair=int(d['rep']),int(d['mode'])
  assert pair not in g[k] and d['rounds']=='4'
  g[k][pair]=d
assert set(g)=={(k,b) for k in ('cold-versions','inline-metadata') for b in ('false','true')}
for k,r in sorted(g.items()):
 assert set(r)=={(i,m) for i in range(7) for m in range(4)}
 for f in ('packs','bundles','kept','pending','manifests','chunks'):
  assert len({x[f] for x in r.values()})==1
 print(*k,*(f+'='+r[0,0][f] for f in ('packs','bundles','kept','pending','manifests','chunks')))
 for m in (2,1,3):
  print(m,*(f+'='+('/'.join(f'{median(int(r[i,m][f])/int(r[i,a][f]) for i in range(7)):.3f}' for a in (0,2))) for f in ('cpu','alloc','allocs')))
