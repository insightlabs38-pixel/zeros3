from collections import defaultdict
from pathlib import Path
from statistics import median
import sys,json
d=defaultdict(dict)
for l in Path(sys.argv[1]).read_text().splitlines():
 if 'LR811 shape=' not in l:continue
 r=dict(x.split('=',1) for x in l.split('LR811 ',1)[1].split())
 k=r['shape'],int(r['pair'])
 assert r['arm'] not in d[k];d[k][r['arm']]=r
assert set(d)=={(s,i) for s in ('burst','stripe','wave') for i in range(6)}
out={}
for shape in ('burst','stripe','wave'):
 pairs=[d[shape,i] for i in range(6)]
 exact=None
 for pair in pairs:
  assert set(pair)=={'stock','coalesce'}
  for v in pair.values():
   x={t:v[t] for t in ('keys','distinct','sha256')}
   if exact is None:exact=x
   assert x==exact
 out[shape]={'exact':exact}
 for k in ('refs','cap_bytes','reload_cap','append_ns','cpu_ns','alloc','compact_ns'):
  a=[int(p['stock'][k]) for p in pairs];b=[int(p['coalesce'][k]) for p in pairs]
  v=[x/y for x,y in zip(b,a)]
  out[shape][k]=dict(stock=median(a),coalesce=median(b),ratio=median(v),wins=sum(r<1 for r in v))
print(json.dumps(out,sort_keys=True,indent=2))
