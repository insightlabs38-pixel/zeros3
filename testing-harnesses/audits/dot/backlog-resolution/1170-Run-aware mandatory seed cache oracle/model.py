"""Exact small serial page-retention oracle with mandatory seeds and run fees."""
import itertools,random,json,sys
import numpy as np
from scipy.optimize import milp,LinearConstraint,Bounds
from scipy.sparse import lil_matrix
# Pages represented by ints, contiguous page indices in same simulated object.
# Synthetic event tuple(kind, tuple(sorted distinct pages)).
def runs(pages):
 return sum(i==0 or p!=pages[i-1]+1 for i,p in enumerate(pages))
def demand_cost(kind,pages,cache,fee,unit):
 miss=tuple(p for p in pages if p not in cache)
 return 0 if kind=='seed' else fee*runs(miss)+unit*len(miss)
def options(pool,b):
 p=tuple(sorted(pool))
 for n in range(min(len(p),b)+1):
  yield from (frozenset(x) for x in itertools.combinations(p,n))
def dp(events,b,fee,unit):
 state={frozenset():0}
 for kind,pages in events:
  new={}
  for cache,v in state.items():
   v+=demand_cost(kind,pages,cache,fee,unit)
   for nxt in options(cache|set(pages),b):
    if v<new.get(nxt,10**20):new[nxt]=v
  state=new
 return min(state.values())
def interval(events,b,fee,unit):
 # Each retention edge links a page's successive occurrences.
 nxt={};prev={};edges=[]
 for t,(kind,pages) in enumerate(events):
  for p in pages:
   if p in prev:
    idx=len(edges);edges.append((p,prev[p],t));nxt[(t,p)]=idx
   prev[p]=t
 cost=[0.0]*len(edges);constant=0;constraints=[]
 # Capacity at cuts after event t.
 for t in range(len(events)-1):
  constraints.append(({i:1 for i,(_,a,z) in enumerate(edges) if a<=t<z},-np.inf,b))
 for t,(kind,pages) in enumerate(events):
  if kind=='seed':continue  # mandatory external cost accounted separately, not saved
  for j,p in enumerate(pages):
   hit=nxt.get((t,p))
   constant+=unit
   if hit is not None:cost[hit]-=unit
   old=nxt.get((t,pages[j-1])) if j and p==pages[j-1]+1 else None
   adj=j>0 and p==pages[j-1]+1
   z=len(cost);cost.append(float(fee))
   # z >= miss(p)-miss(previous adjacent); when not adjacent, previous miss=0.
   # miss(p)=1-x(hit); first occurrence means hit=0.
   coeff={z:1}
   if hit is not None:coeff[hit]=coeff.get(hit,0)+1
   if adj:
    if old is not None:coeff[old]=coeff.get(old,0)-1
    low=0
   else:low=1
   constraints.append((coeff,low,np.inf))
   # Force actual run start accounting even when fee=0.
   coeff={z:1}
   if hit is not None:coeff[hit]=coeff.get(hit,0)+1
   constraints.append((coeff,-np.inf,1))
   if adj:
    coeff={z:1}
    if old is not None:coeff[old]=coeff.get(old,0)-1
    constraints.append((coeff,-np.inf,0))
 if not cost:return constant
 A=lil_matrix((len(constraints),len(cost)),dtype=float);lo=[];hi=[]
 for i,(row,l,u) in enumerate(constraints):
  for k,v in row.items():A[i,k]=v
  lo.append(l);hi.append(u)
 res=milp(np.array(cost),integrality=np.ones(len(cost)),bounds=Bounds(0,1),constraints=LinearConstraint(A.tocsr(),lo,hi),options={'time_limit':20})
 if not res.success:raise RuntimeError(res.message)
 selected=np.rint(res.x).astype(int)
 # Independently replay retention state and objective rather than trust rounded solver.
 val=0
 for t,(kind,pages) in enumerate(events):
  before={p for i,(p,a,z) in enumerate(edges) if a<t<=z and selected[i]}
  assert len(before)<=b
  val+=demand_cost(kind,pages,before,fee,unit)
  after={p for i,(p,a,z) in enumerate(edges) if a<=t<z and selected[i]}
  assert len(after)<=b
  assert after<=before|set(pages)
 assert abs(val-(constant+res.fun))<1e-6,(val,constant+res.fun)
 return val
def online(events,b,fee,unit,protect):
 # Simplified page-clocks, NOT actual native sampled extent cache.
 cache={};clock=0;val=0
 for kind,pages in events:
  val+=demand_cost(kind,pages,cache,fee,unit)
  for p in pages:
   clock+=1
   if kind=='seed' and protect and p in cache:continue
   cache[p]=(clock,kind=='demand')
   while len(cache)>b:
    x=min(cache,key=lambda q:(cache[q][1] if protect else False,cache[q][0],q))
    del cache[x]
 return val
def main():
 r=random.Random(1170);checks=0
 for _ in range(100):
  ev=[]
  for j in range(r.randrange(4,10)):
   a=r.randrange(5);z=min(6,a+r.randrange(1,4));ev.append(('seed' if r.random()<.25 else 'demand',tuple(range(a,z))))
  cap=r.randrange(1,5);fee=r.randrange(0,5);unit=r.randrange(1,4)
  a=dp(ev,cap,fee,unit);c=interval(ev,cap,fee,unit)
  assert a==c,(ev,cap,fee,unit,a,c);checks+=1
 print(json.dumps({'random_exact_checks':checks}))
 workloads={
  'reuse_after_proof':[('demand',(1,2)),('demand',(1,2)),('seed',(4,5,6)),('seed',(7,8,9)),('demand',(1,2)),('demand',(5,6)),('demand',(1,2)),('demand',(7,8))],
  'shifting_set':[('demand',(1,2)),('demand',(1,2)),('seed',(3,4,5)),('seed',(6,7,8)),('demand',(6,7)),('demand',(6,7)),('demand',(7,8)),('demand',(6,7))],
  'overlap_runs':[('demand',(0,1,2)),('demand',(3,4,5)),('seed',(0,1,2,3)),('demand',(1,2,3)),('demand',(0,1,2)),('demand',(4,5,6)),('demand',(3,4,5)),('demand',(1,2,3))],
  'alternating_scan':[('seed',(0,1,2)),('demand',(0,1)),('seed',(3,4,5)),('demand',(0,1)),('seed',(6,7,8)),('demand',(3,4)),('seed',(0,1,2)),('demand',(0,1))],
 }
 for name,ev in workloads.items():
  for cap in (2,4,6):
   for fee in (0,1,8,32):
    unit=1;a=dp(ev,cap,fee,unit);c=interval(ev,cap,fee,unit);assert a==c
    proof=sum(fee*runs(p)+unit*len(p) for k,p in ev if k=='seed')
    print(json.dumps(dict(workload=name,budget=cap,fee=fee,unit=unit,opt=a,lru=online(ev,cap,fee,unit,False),protect=online(ev,cap,fee,unit,True),mandatory_seed=proof)))
if __name__=='__main__':main()
