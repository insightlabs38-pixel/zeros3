from pathlib import Path
from statistics import median
from collections import defaultdict
import sys
num=sys.argv[2] if len(sys.argv)>2 else '2320'
g=defaultdict(dict)
for line in Path(sys.argv[1]).read_text().splitlines():
 if f'MA{num} row ' not in line: continue
 v=dict(x.split('=',1) for x in line.split(f'MA{num} row ',1)[1].split())
 k=tuple(v[n] for n in ('source','total','kind'))
 rid=tuple(int(v[n]) for n in ('rep','mode','seq'))
 assert rid not in g[k] and v['requests']=='48'
 assert 0<=int(v['slice_cache_bytes'])<=int(v['budget'])
 g[k][rid]=v
assert len(g)==(24 if num=='2320' else 16)
arms=3 if num=='2320' else 5
for k,rows in sorted(g.items()):
 assert set(rows)=={(r,m,w) for r in range(3) for m in range(arms) for w in range(5)}
 print(*k)
 for ws in (range(5),range(1,5)):
  for mode in (2,1,3,4) if arms==5 else (2,1):
   values=[]
   for col in ('gets','bytes','cpu','wall','whole95','range95'):
    def vals(m):
     pred=median if col.endswith('95') else sum
     return [pred(int(rows[r,m,w][col]) for w in ws) for r in range(3)]
    x=vals(mode)
    def stat(k):
     y=vals(k)
     return f'{median(j/i for i,j in zip(y,x)):.3f}' if all(y) else f'abs{median(x):g}/{median(y):g}'
    values.append(f'{col}={stat(0)};{stat(2)}')
   print(f' waves={ws.start}-{ws.stop-1} mode={mode} '+' '.join(values))
