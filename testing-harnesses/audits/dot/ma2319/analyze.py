from pathlib import Path
from statistics import median
from collections import defaultdict
import sys
g=defaultdict(dict)
for l in Path(sys.argv[1]).read_text().splitlines():
 if 'MA2319 row ' not in l: continue
 v=dict(x.split('=',1) for x in l.split('MA2319 row ',1)[1].split())
 k=tuple(v[n] for n in ('source','workers','kind','warm'))
 rid=tuple(int(v[n]) for n in ('rep','mode'))
 assert rid not in g[k] and v['requests']=='48'
 g[k][rid]=v
assert len(g)==16
for k,rows in sorted(g.items()):
 assert set(rows)=={(r,m) for r in range(6) for m in range(3)}
 counter_row=[]
 for f in ('gets','bytes','alloc','allocs','cpu','wall'):
  vals=lambda m:[int(rows[r,m][f]) for r in range(6)]
  c, b, aa=vals(1),vals(0),vals(2)
  rat=lambda x,y: f'{median(j/i for i,j in zip(x,y)):.3f}' if all(x) else f'{median(y):g}/{median(x):g}'
  counter_row.append(f'{f}={rat(b,c)}/{rat(aa,c)}/{rat(b,aa)}')
 print(*k,*counter_row)
