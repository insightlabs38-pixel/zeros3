from pathlib import Path
from statistics import median
from collections import defaultdict
import sys
g=defaultdict(dict)
for line in Path(sys.argv[1]).read_text().splitlines():
 if 'MA2328 row ' not in line: continue
 v=dict(x.split('=',1) for x in line.partition('MA2328 row ')[2].split())
 k=v['source'],v['fixture']
 r,m=int(v['rep']),int(v['mode'])
 assert (r,m) not in g[k]
 g[k][r,m]=v
assert len(g)>=6 and len({k[0] for k in g})==2
for source in {k[0] for k in g}:
 assert {(source,'synthetic4096'),(source,'synthetic65536')} <= g.keys()
 assert any(k[0]==source and k[1].startswith('native') for k in g)
for k,rows in sorted(g.items()):
 assert set(rows)=={(r,m) for r in range(7) for m in range(4)}
 for f in ('entries','sidebytes','parse_n','keys','fingerprint'):
  assert len({v[f] for v in rows.values()})==1,f
 b=int(rows[0,0]['sidebytes']); n=int(rows[0,0]['entries'])
 print(*k,f'{n=} {b=}')
 for m in (2,1,3):
  d=int(rows[0,m]['dirbytes']); base=int(rows[0,0]['dirbytes'])
  print(' arm',m,'dir_bytes',d,'total_charge_ratio',f'{(b+d)/(b+base):.3f}',end=' ')
  for metric in ('parsecpu','parsealloc','parsemalloc','lookupcpu'):
   val=lambda m,r:int(rows[r,m][metric])
   print(metric+'='+'/'.join(f'{median(val(m,r)/val(k,r) for r in range(7) if val(k,r)>0):.3f}' for k in (0,2)),end=' ')
  print()
