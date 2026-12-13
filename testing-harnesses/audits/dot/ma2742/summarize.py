from collections import defaultdict
from pathlib import Path
from statistics import median
import sys,json
runs=defaultdict(dict)
for l in Path(sys.argv[1]).read_text().splitlines():
 if 'MA2742 workers=' not in l:continue
 r=dict(x.split('=',1) for x in l.split('MA2742 ',1)[1].split())
 k=int(r['workers']),int(r['pair']);a=r['arm']
 assert a not in runs[k];runs[k][a]=r
assert set(runs)=={(w,i) for w in (1,4) for i in range(6)}
out={}
for w in (1,4):
 rows=[runs[w,i] for i in range(6)]
 sha=None
 for a in rows:
  assert set(a)=={'old-a','old-b','outside'}
  for d in a.values():
   assert int(d['calls'])==624
   if sha is None:sha=d['sha256']
   assert sha==d['sha256']
 data={'exact_sha256':sha}
 for arm in ('old-b','outside'):
  t={}
  for k in 'elapsed_ns cpu_ns wait_p95_ns wait_p99_ns held_p95_ns held_p99_ns held_max_ns builds build_max_ns'.split():
   base=[int(x['old-a'][k]) for x in rows];v=[int(x[arm][k]) for x in rows]
   rat=[r/a for r,a in zip(v,base) if a]
   t[k]=dict(baseline=median(base),candidate=median(v),ratio=median(rat) if rat else None,wins=sum(b<a for a,b in zip(base,v)),losses=sum(b>a for a,b in zip(base,v)),ratios=rat)
  data[arm]=t
 out[w]=data
print(json.dumps(out,sort_keys=True,indent=2))
