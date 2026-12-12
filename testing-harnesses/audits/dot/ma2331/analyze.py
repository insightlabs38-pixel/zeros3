from pathlib import Path
from collections import defaultdict
from statistics import median
import sys
g=defaultdict(dict)
for l in Path(sys.argv[1]).read_text().splitlines():
 if 'MA2331 row ' not in l:continue
 x=dict(a.split('=',1) for a in l.partition('MA2331 row ')[2].split())
 k=int(x['n']),x['kind'],int(x['workers']); rid=int(x['rep']),int(x['mode'])
 assert rid not in g[k] and x['requests']=='32768'
 g[k][rid]=x
assert set(g)=={(n,k,w) for n in (16,256,2048) for k in ('one','hot-plus','rotate') for w in (1,8)}
for k,rows in sorted(g.items()):
 assert set(rows)=={(r,m) for r in range(5) for m in range(4)}
 print(*k)
 for m in (2,1,3):
  q=[]
  for f in ('cpu','wall','allocs'):
   counts=lambda arm:[int(rows[r,arm][f]) for r in range(5)]
   a=counts(m)
   def fold(b):
    if not all(b):return f'abs{median(a):g}/{median(b):g}'
    return f'{median(x/y for x,y in zip(a,b)):.3f}'
   q.append(f+'='+fold(counts(0))+';'+fold(counts(2)))
  print(' arm',m,*q)
