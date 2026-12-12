from pathlib import Path
from statistics import median
from collections import defaultdict
import sys
g=defaultdict(dict)
for l in Path(sys.argv[1]).read_text().splitlines():
 if 'MA2388 row ' not in l:continue
 d=dict(x.split('=') for x in l.split('MA2388 row ')[1].split())
 k=int(d['n']),d['tied']
 pair=int(d['rep']),int(d['mode'])
 assert pair not in g[k] and d['rounds']=='6'
 g[k][pair]=d
assert len(g)==4
for k,r in sorted(g.items()):
 assert len(r)==18
 print(*k)
 for m in (2,1):
  ratio=lambda f:'/'.join(f'{median(int(r[i,m][f])/int(r[i,b][f]) for i in range(6)):.3f}' for b in (0,2))
  print(m,*(f+'='+ratio(f) for f in ('cpu','alloc','allocs')))
