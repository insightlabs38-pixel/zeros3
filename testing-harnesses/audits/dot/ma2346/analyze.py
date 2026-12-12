from pathlib import Path
from statistics import median
from collections import defaultdict
import sys
g=defaultdict(dict)
for l in Path(sys.argv[1]).read_text().splitlines():
 if 'MA2346 row ' not in l:continue
 v=dict(x.split('=',1) for x in l.partition('MA2346 row ')[2].split())
 k=v['source'],int(v['workers'])
 rid=tuple(int(v[n]) for n in ('rep','mode','seq'))
 assert rid not in g[k] and v['requests']=='48' and v['kind']=='whole' and v['span_bytes']=='0' and v['resident']=='0'
 g[k][rid]=v
assert len(g)==4
for k,rows in sorted(g.items()):
 assert set(rows)=={(r,m,w) for r in range(7) for m in range(5) for w in range(5)}
 print(*k)
 for ws in (range(1),range(1,5)):
  for mode in (2,1,3,4):
   print(f' waves={ws.start}-{ws.stop-1} arm={mode}')
   sums=lambda m,f:[sum(int(rows[r,m,w][f]) for w in ws) for r in range(7)]
   for f in ('gets','bytes','index_hits','alloc','allocs','cpu','wall','minflt','majflt','involuntary'):
    a,b,c=sums(mode,f),sums(0,f),sums(2,f)
    report=lambda x:f'{median(p/q for p,q in zip(a,x)):.3f}' if all(x) else f'abs{median(a):g}/{median(x):g}'
    print(f,median(a),report(b),report(c),'<1.15:'+str(sum(p<=1.15*q for p,q in zip(a,b))),'<1.15:'+str(sum(p<=1.15*q for p,q in zip(a,c))))
