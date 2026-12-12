from pathlib import Path
from statistics import median
from collections import defaultdict
import sys
g=defaultdict(dict)
for l in Path(sys.argv[1]).read_text().splitlines():
 if 'MA2356 row ' not in l:continue
 v=dict(x.split('=',1) for x in l.partition('MA2356 row ')[2].split())
 k=v['source'],v['kind']; rid=tuple(int(v[n]) for n in ('rep','mode','seq'))
 assert rid not in g[k] and v['requests']=='48'
 if rid[2]==0 and v['kind']!='whole':assert int(v['index_slots'])>0
 g[k][rid]=v
assert len(g)==6
for k,rows in sorted(g.items()):
 assert set(rows)=={(r,m,w) for r in range(5) for m in (0,1,2,3,5) for w in range(5)}
 print(*k)
 for ws in (range(5),range(1,5)):
  for m in (2,1,3,5):
   stats=[]
   for f in ('gets','bytes','alloc','allocs','cpu','wall'):
    def get(m):
     return [sum(int(rows[r,m,w][f]) for w in ws) for r in range(5)]
    v=get(m)
    def ratio(y):return f'{median(a/b for a,b in zip(v,y)):.3f}' if all(y) else f'abs{median(v):g}/{median(y):g}'
    stats.append(f+'='+ratio(get(0))+';'+ratio(get(2)))
   print(f' waves={ws.start}-{ws.stop-1} arm={m}',*stats)
