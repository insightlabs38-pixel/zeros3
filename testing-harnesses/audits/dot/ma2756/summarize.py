from collections import defaultdict
from pathlib import Path
from statistics import median
import sys,json
d=defaultdict(dict)
for l in Path(sys.argv[1]).read_text().splitlines():
 if 'MA2756 shape=' not in l:continue
 r=dict(x.split('=',1) for x in l.split('MA2756 ',1)[1].split());key=(int(r['shape']),int(r['pair']))
 assert r['arm'] not in d[key]
 d[key][r['arm']]=r
assert set(d)=={(n,p) for n in range(3) for p in range(6)}
out={}
for n in range(3):
 p=[d[n,k] for k in range(6)];exact=None
 for pair in p:
  assert set(pair)=={'stock','fused'}
  for v in pair.values():
   t={k:v[k] for k in ('groups','files_bytes','live','sha256')}
   if exact is None:exact=t
   assert exact==t
 q={'exact':exact}
 for k in ('alloc','elapsed_ns','cpu_ns'):
  a=[int(v['stock'][k]) for v in p];b=[int(v['fused'][k]) for v in p]
  rr=[y/x for x,y in zip(a,b)]
  q[k]=dict(stock=median(a),fused=median(b),ratio=median(rr),wins=sum(x<1 for x in rr))
 out[n]=q
print(json.dumps(out,indent=2,sort_keys=True))
