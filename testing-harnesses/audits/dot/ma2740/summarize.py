from collections import defaultdict
from pathlib import Path
from statistics import median
import sys,json
rows=defaultdict(dict)
for line in Path(sys.argv[1]).read_text().splitlines():
 if 'MA2740 n=' not in line:continue
 x=dict(e.split('=',1) for e in line.split('MA2740 ',1)[1].split())
 key=(int(x['n']),int(x['pair']));arm=x['arm']
 assert arm not in rows[key];rows[key][arm]=x
assert set(rows)=={(n,i) for n in (768,8192) for i in range(6)}
out={}
for n in (768,8192):
 ids=None
 a=[rows[n,i] for i in range(6)]
 for p in a:
  assert set(p)==({'owner-a','hint'} if n==768 else {'owner-a','owner-b','hint'})
  for d in p.values():
   sig={k:d[k] for k in ('packs','checks','sha256')}
   if ids is None:ids=sig
   assert ids==sig
 out[n]=dict(exact=ids)
 for v in ('hint','owner-b'):
  if v not in a[0]:continue
  e={}
  for k in ('elapsed_ns','cpu_ns','first_ns','p95_ns','max_ns','alloc'):
   old=[int(p['owner-a'][k]) for p in a];new=[int(p[v][k]) for p in a]
   r=[x/y for x,y in zip(new,old)]
   threshold={'cpu_ns':1.05,'elapsed_ns':1.08,'p95_ns':1.05}.get(k)
   e[k]=dict(median_ratio=median(r),ratios=r,baseline=median(old),candidate=median(new),losses=sum(z>1 for z in r),
              fails_gate=bool(threshold and median(r)>threshold and sum(z>1 for z in r)>=5))
  out[n][v]=e
print(json.dumps(out,sort_keys=True,indent=2))
