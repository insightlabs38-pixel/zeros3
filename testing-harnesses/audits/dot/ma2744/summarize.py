from collections import defaultdict
from pathlib import Path
from statistics import median
import sys,json
matrix=defaultdict(dict)
for l in Path(sys.argv[1]).read_text().splitlines():
 if 'MA2744 shape=' not in l:continue
 r=dict(x.split('=',1) for x in l.split('MA2744 ',1)[1].split())
 key=(int(r['shape']),int(r['pair']))
 assert r['arm'] not in matrix[key]
 matrix[key][r['arm']]=r
assert set(matrix)=={(g,r) for g in range(2) for r in range(8)}
groups={}
for g in range(2):
 exact=None; rows=[matrix[g,i] for i in range(8)]
 for p in rows:
  assert set(p)=={'stock','reuse','presize','both'}
  for a in p.values():
   x={k:a[k] for k in ('groups','files_bytes','live','sha256')}
   if exact is None:exact=x
   assert x==exact
 out={'exact':exact}
 for arm in ['presize','reuse','both']:
  out[arm]={}
  for k in ('elapsed_ns','cpu_ns','alloc'):
   a=[int(p['stock'][k]) for p in rows];b=[int(p[arm][k]) for p in rows]
   ratios=[v/u for u,v in zip(a,b)]
   out[arm][k]=dict(stock=median(a),candidate=median(b),ratio=median(ratios),wins=sum(v<1 for v in ratios),losses=sum(v>1 for v in ratios),all=ratios)
 groups[g]=out
print(json.dumps(groups,sort_keys=True,indent=2))
