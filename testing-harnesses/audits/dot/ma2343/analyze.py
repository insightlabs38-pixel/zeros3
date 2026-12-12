from pathlib import Path
from statistics import median
from collections import defaultdict
import sys
g=defaultdict(dict)
for l in Path(sys.argv[1]).read_text().splitlines():
 if 'MA2343 row ' not in l:continue
 v=dict(x.split('=',1) for x in l.partition('MA2343 row ')[2].split())
 k=v['source'],v['kind'],int(v['resident']);rid=tuple(int(v[x]) for x in ('rep','mode','seq'))
 assert rid not in g[k] and v['requests']=='48' and int(v['index_slots'])>=k[-1]
 g[k][rid]=v
assert len(g)==12
for k,rows in sorted(g.items()):
 assert set(rows)=={(r,m,w) for r in range(3) for m in range(5) for w in range(5)}
 print(*k)
 for ws in (range(5),range(1,5)):
  for m in (2,1,3,4):
   stats=[]
   for f in ('gets','bytes','index_hits','span_bytes','alloc','allocs','cpu','wall'):
    def get(m):return [sum(int(rows[r,m,w][f]) for w in ws) for r in range(3)]
    v=get(m)
    def ratio(y):return f'{median(a/b for a,b in zip(v,y)):.3f}' if all(y) else f'abs{median(v):g}/{median(y):g}'
    stats.append(f+'='+ratio(get(0))+';'+ratio(get(2)))
   print(f' waves={ws.start}-{ws.stop-1} arm={m}',*stats)
 print(' combined / borrow-only across five waves')
 for f in ('gets','bytes','index_hits','alloc','allocs','cpu','wall'):
  a=[sum(int(rows[r,4,w][f]) for w in range(5)) for r in range(3)]
  b=[sum(int(rows[r,3,w][f]) for w in range(5)) for r in range(3)]
  print(f, f'{median(x/y for x,y in zip(a,b)):.3f}' if all(b) else f'abs{median(a):g}/{median(b):g}')
