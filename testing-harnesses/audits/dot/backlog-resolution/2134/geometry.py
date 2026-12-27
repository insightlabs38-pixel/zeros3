"""Topology geometry only; exact coefficient proof and actual recoveries are in mr_h2.py."""
import json,random,collections
from field_reference import K
from mr_h2 import feasible
for g in (8,16,30):
 for layout in ('contiguous','interleaved'):
  loc={}
  if layout=='interleaved':loc.update({i:i%g for i in range(K)})
  else:
   start=0
   for j in range(g):
    count=K//g+(j<K%g)
    loc.update({i:j for i in range(start,start+count)});start+=count
  loc[K]=0;loc[K+1]=min(1,g-1)
  loc.update({K+2+j:j for j in range(g)})
  rnd=random.Random(2134+g)
  n=len(loc);p=g+2
  for m in sorted(set((1,2,3,4,5,6,8,10,12,16,18,24,30,32))):
   trials=2000
   random_mixed=sum(feasible(rnd.sample(range(n),m),loc,g) for _ in range(trials))
   random_data=sum(feasible(rnd.sample(range(K),m),loc,g) for _ in range(trials))
   burst=sum(feasible(range(start,start+m),loc,g) for start in range(K-m+1))
   print(json.dumps(dict(groups=g,layout=layout,parity=p,loss=m,random_mixed=random_mixed,random_data=random_data,trials=trials,burst=burst,burst_trials=K-m+1)))
