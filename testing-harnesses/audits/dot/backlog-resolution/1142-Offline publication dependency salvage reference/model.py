"""Offline dependency-closure salvage economics, no native-store modification."""
import random,statistics
def workload(kind,n=1200,seed=41):
 rng=random.Random(seed);records=[];pubs=[];last={}
 def add():
  i=len(records);records.append(i);return i
 shared=[add() for _ in range(192)] if kind=='snapshot-shared' else []
 for i in range(n):
  key=i%32
  if kind=='independent': deps=set(add() for _ in range(5))
  elif kind=='append-chain':
   deps=set(last.get(key,()))|{add(),add()}
  elif kind=='snapshot-shared':
   deps=set(rng.sample(shared,8))|{add(),add(),add()}
  elif kind=='mixed':
   deps=(set(last.get(key,())) if i%4!=0 else set())|{add(),add()}
  else:raise ValueError(kind)
  # Durable publication witness itself must be present, not merely payload.
  witness=add();deps.add(witness)
  last[key]=deps;pubs.append((witness,frozenset(deps)))
 return records,pubs
def evaluate(kind,mode,frac,seed):
 rec,pubs=workload(kind,seed=41);r=random.Random(seed);n=max(1,round(len(rec)*frac))
 if mode=='isolated':missing=set(r.sample(rec,n))
 elif mode=='contiguous':p=r.randrange(0,len(rec)-n+1);missing=set(range(p,p+n))
 elif mode=='tail':missing=set(rec[-n:])
 else:raise ValueError(mode)
 prefix=min(missing)
 # Conservative prefix recovery only returns complete publications before first missing record.
 strict=[i for i,(w,deps) in enumerate(pubs) if w<prefix and max(deps)<prefix]
 # Independent offline evidence: do not publish these as a healthy consistent store.
 salvage=[i for i,(w,deps) in enumerate(pubs) if not deps & missing]
 assert set(strict)<=set(salvage)
 assert all(not pubs[i][1]&missing for i in salvage)
 return len(strict),len(salvage)
if __name__=='__main__':
 for kind in ('independent','append-chain','snapshot-shared','mixed'):
  for mode in ('isolated','contiguous','tail'):
   for frac in (0.001,0.01):
    rows=[evaluate(kind,mode,frac,i+1) for i in range(20)]
    strict=statistics.median(a for a,b in rows);salvage=statistics.median(b for a,b in rows)
    print(kind,mode,frac,'median_prefix',strict,'median_complete_closure',salvage,'total',1200,'range_complete',min(b for a,b in rows),max(b for a,b in rows))
