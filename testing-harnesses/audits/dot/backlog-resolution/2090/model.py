"""Single reader, fixed 4MiB units, independent consumer links.
Transparent scheduling model only; not native timing or full concurrency.
"""
import collections,heapq,itertools,json,math,pathlib
from fractions import Fraction
def run(seq,rates,arrivals,storage,budget,policy):
 N=len(seq);U=sorted(set(itertools.chain.from_iterable(seq)))
 need={u:set() for u in U}
 for k,s in enumerate(seq):
  for j,u in enumerate(s):need[u].add((k,j))
 def rank(u):
  return min((Fraction(j,len(seq[k])) if policy=='fraction' else j,k,j,u) for k,j in need[u])
 order=sorted(U,key=rank);ranked={u:i for i,u in enumerate(order)}
 pos=[0]*N;active=[False]*N;busy=[False]*N;finish=[None]*N;first=[None]*N
 events=[];serial=0
 def event(t,kind,k,u=None):
  nonlocal serial
  serial+=1;heapq.heappush(events,(t,serial,kind,k,u))
 for k,a in enumerate(arrivals):event(a,'start',k)
 held=set();pins=collections.Counter();seen=set();loading=None
 reads=rereads=evictions=peak=0;nexti=0;t=0.
 def distance(u):return min((j-pos[k] for k,j in need[u]),default=math.inf)
 def remove(u):
  if u in held and not pins[u] and not need[u]:held.remove(u)
 def mayread():
  nonlocal nexti,rereads,reads,evictions,loading
  if loading is not None:return
  waiting={seq[k][pos[k]] for k in range(N) if active[k] and not busy[k] and pos[k]<len(seq[k]) and seq[k][pos[k]] not in held}
  if waiting:u=min(waiting,key=lambda x:ranked[x])
  else:
   while nexti<len(order) and (order[nexti] in seen or not need[order[nexti]]):nexti+=1
   if nexti==len(order):return
   u=order[nexti];far=distance(u)
   if far>8:return
   while len(held)+1>budget:
    cand=[v for v in held if not pins[v] and need[v] and distance(v)>far]
    if not cand:return
    v=max(cand,key=lambda x:(distance(x),-ranked[x]));held.remove(v);evictions+=1
   nexti+=1
  reads+=1;rereads+=u in seen;seen.add(u);loading=u
  event(t+4/storage,'read',0,u)
 def maycopy():
  for k in range(N):
   if not active[k] or busy[k] or pos[k]==len(seq[k]):continue
   u=seq[k][pos[k]]
   if u in held:
    pins[u]+=1;busy[k]=True
    if first[k] is None:first[k]=t
    event(t+4/rates[k],'copy',k,u)
 while events:
  t,_,kind,k,u=heapq.heappop(events)
  if kind=='start':active[k]=True
  elif kind=='read':
   assert u==loading;loading=None;held.add(u);peak=max(peak,len(held));remove(u)
  else:
   assert seq[k][pos[k]]==u;need[u].remove((k,pos[k]));pins[u]-=1;busy[k]=False;pos[k]+=1;remove(u)
   if pos[k]==len(seq[k]):finish[k]=t
  maycopy();mayread()
  if all(v is not None for v in finish):break
 assert all(x is not None for x in finish),(seq,pos,held,loading)
 return dict(makespan=max(finish),first=max(first),finish=finish,spread=max(finish)-min(finish),reads=reads,rereads=rereads,peak_units=peak,evictions=evictions)
def inputs(sizes,shared):
 # Distinct consumers share ordered units at controlled periodic intervals.
 out=[]
 for k,n in enumerate(sizes):
  out.append([j if shared and j%shared==0 else 100000*(k+1)+j for j in range(n)])
 return out
results=[]
for sizes in [(32,32,32,32),(8,16,64,128),(8,8,16,128),(16,32,64,64)]:
 for shared in [0,2,1]:
  seq=inputs(sizes,shared)
  for rates in [(100,100,100,100),(100,100,100,25),(25,25,25,100),(500,500,500,500)]:
   for storage in [100,400]:
    for budget in [8,32]:
     for arrivals in [(0,0,0,0),(0,0,.5,1.0)]:
      a=run(seq,rates,arrivals,storage,budget,'bytes');b=run(seq,rates,arrivals,storage,budget,'fraction')
      results.append(dict(sizes=sizes,sharing_period=shared,rates=rates,storage=storage,budget=budget,arrivals=arrivals,baseline=a,fraction=b,ratio=b['makespan']/a['makespan']))
out=pathlib.Path(__file__).parent/'model.json'
out.write_text(json.dumps(results,indent=2)+'\n')
r=[x['ratio'] for x in results]
print('scenarios',len(r),'wins',sum(x<.995 for x in r),'losses',sum(x>1.005 for x in r),'range',min(r),max(r),'median',sorted(r)[len(r)//2])
for key in ['reads','rereads','spread','peak_units']:
 print(key,'improved',sum(x['fraction'][key]<x['baseline'][key] for x in results),'worse',sum(x['fraction'][key]>x['baseline'][key] for x in results))
for k in [min(results,key=lambda x:x['ratio']),max(results,key=lambda x:x['ratio'])]:print(json.dumps(k))
