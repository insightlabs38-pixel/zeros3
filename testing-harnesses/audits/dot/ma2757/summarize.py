from collections import defaultdict
from pathlib import Path
from statistics import median
import sys,json
d=defaultdict(dict)
for l in Path(sys.argv[1]).read_text().splitlines():
 if 'MA2757 shape=' not in l:continue
 r=dict(x.split('=',1) for x in l.split('MA2757 ',1)[1].split());key=(r['shape'],int(r['pair']))
 assert r['arm'] not in d[key]
 d[key][r['arm']]=r
names=('pure','mixed','legacy')
assert set(d)=={(n,p) for n in names for p in range(4)}
out={}
for n in names:
 p=[d[n,k] for k in range(4)];exact=None
 for pair in p:
  assert set(pair)=={'stock','files','regroup','both'}
  for v in pair.values():
   t={k:v[k] for k in ('keys','moved','stale','sha256')}
   if exact is None:exact=t
   assert exact==t
 q={'exact':exact}
 for arm in ('files','regroup','both'):
  q[arm]={}
  for k in ('list_ns','list_alloc','regroup_ns','regroup_alloc'):
   a=[int(v['stock'][k]) for v in p];b=[int(v[arm][k]) for v in p]
   rr=[y/x for x,y in zip(a,b) if x]
   q[arm][k]=dict(stock=median(a),variant=median(b),ratio=median(rr) if rr else None,
                  wins=sum(y<x for x,y in zip(a,b)),losses=sum(y>x for x,y in zip(a,b)))
 out[n]=q
print(json.dumps(out,indent=2,sort_keys=True))
