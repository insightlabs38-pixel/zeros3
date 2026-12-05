"""Variable-byte index-cache workload replays; observed asynchronous stock and sequential sensitivity."""
import csv,sys,collections as c
from pathlib import Path
out=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
out.writerow(("family","policy","horizon","budget_B","requests","builds","build_B","hits","inflight","evictions","union_bypass","seed_entries","seed_B"))
def extract(p):
 ev=[(a,k,int(n)) for a,k,n in (x.split() for x in p.read_text().splitlines())]
 assert ev[0][0]=='Q'
 budget=ev[0][2]
 initial=[(k,n) for a,k,n in ev if a=='I']
 resident=dict(initial)
 pending=set();order=c.OrderedDict(initial)
 starts=hits=joins=builds=buildB=e=union=0
 sizes={k:n for a,k,n in ev if a in 'IBH'}
 tape=[]
 for a,k,n in ev[1:]:
  if a=='I':continue
  if a=='M':
   assert k not in resident and k not in pending,(p,a,k)
   pending.add(k); tape.append(k); starts+=1
  elif a=='H':
   assert k in resident and resident[k]==n,(p,a,k)
   order.move_to_end(k);hits+=1;tape.append(k)
  elif a=='J':
   assert k in pending,(p,a,k)
   joins+=1;tape.append(k)
  elif a=='B':
   assert k in pending,(p,a,k)
   pending.remove(k);builds+=1;buildB+=n
   if n<=budget:
    resident[k]=n;order[k]=n
  elif a=='E':
   assert k in resident and resident[k]==n,(p,a,k,n)
   assert next(iter(order))==k,(p,a,k,n)
   del resident[k];del order[k];e+=1
  elif a=='U':
   union+=1
  else:raise ValueError(a)
 assert not pending and starts==builds,(p,starts,builds,pending)
 return budget,initial,tape,sizes,(builds,buildB,hits,joins,e,union)

def replay(tape,initial,sizes,budget,horizon,mode):
 mem=c.OrderedDict(initial)
 used=sum(mem.values())
 hits=misses=charged=evicts=0
 due=c.defaultdict(c.deque)
 for i,k in enumerate(tape):due[k].append(i)
 for i,k in enumerate(tape):
  assert due[k].popleft()==i
  if k in mem:mem.move_to_end(k);hits+=1;continue
  misses+=1;n=sizes[k];charged+=n
  if n>budget:continue
  if mode=="future" and (not due[k] or due[k][0]-i>horizon):continue
  while used+n>budget:
   if mode=="lru":old=next(iter(mem))
   else:
    def rank(x):
     nxt=due[x][0]-i if due[x] and due[x][0]-i<=horizon else 10**9
     return (nxt,mem[x])
    old=max(mem,key=rank)
   used-=mem.pop(old);evicts+=1
  mem[k]=n;used+=n
 return misses,charged,hits,evicts

for p in map(Path,sys.argv[1:]):
 f=p.stem.removeprefix("index-")
 base,init,tape,sizes,(measured,mB,hi,jo,ev,u)=extract(p)
 ib=sum(n for _,n in init)
 out.writerow((f,"observed-async",0,base,len(tape),measured,mB,hi,jo,ev,u,len(init),ib))
 for capacity in (base,base+base//2,2*base):
  for mode,hor in (("lru",0),("future",32),("future",128),("future",len(tape)+1)):
   m,q,h,e=replay(tape,init,sizes,capacity,hor,mode)
   out.writerow((f,mode,hor,capacity,len(tape),m,q,h,0,e,u,len(init),ib))
