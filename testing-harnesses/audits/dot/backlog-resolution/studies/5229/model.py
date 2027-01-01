from __future__ import annotations
from collections import deque
from dataclasses import dataclass,replace
import hashlib,json,random,sys
import numpy as np
from sklearn.datasets import load_digits
from trainer3488 import pack,decode,step,wire
N=2;H=2;L=2;V=3
def slot(h,p,v):return (h*N+p)*L+((v-1)%L)
def bit(p,v):return 1<<((v-1)*N+p)
@dataclass(frozen=True)
class State:
 slots:tuple[int,...]
 stable:tuple[int,...]
 pins:tuple[int,...] # each holder 0 or packed p/version+1
 disk:int
def initial():
 a=[0]*(H*N*L)
 for h in range(H):
  for p in range(N):a[slot(h,p,1)]=1
 return State(tuple(a),(1,)*H,(0,)*H,0)
def pin_id(p,v):return (v-1)*N+p+1
def pin_pair(x):return ((x-1)%N,(x-1)//N+1)
def full(s,v,holders=range(H)):return all(any(s.slots[slot(h,p,v)]==v for h in holders) for p in range(N))
def allcopies(s,v):return all(s.slots[slot(h,p,v)]==v for h in range(H) for p in range(N))
def durable(s,v):return all(s.disk&bit(p,v) for p in range(N))
def state_set(a,i,v):return a[:i]+(v,)+a[i+1:]
def transitions(s,with_disk):
 for h in range(H):
  for p in range(N):
   for v in range(2,V+1):
    i=slot(h,p,v);old=s.slots[i]
    if old==v:continue
    # Positive, monotonically ordered version receipt in each producer lane;
    # cannot replace a holder's retained stable version or active disk pin.
    if old and (old>=v or old>=s.stable[h]):continue
    if s.pins[h] and slot(h,*pin_pair(s.pins[h]))==i:continue
    if s.slots[slot(h,p,v-1)]!=v-1 and s.stable[h]<v-1:continue
    yield ('complete',h,p,v),replace(s,slots=state_set(s.slots,i,v))
  for v in range(s.stable[h]+1,V+1):
   if not allcopies(s,v):continue
   if s.pins[h] and pin_pair(s.pins[h])[1]<v:continue
   yield ('stable',h,v),replace(s,stable=state_set(s.stable,h,v))
  if with_disk:
   if s.pins[h]:
    p,v=pin_pair(s.pins[h]);assert s.slots[slot(h,p,v)]==v
    yield ('disk-complete',h,p,v),replace(s,pins=state_set(s.pins,h,0),disk=s.disk|bit(p,v))
   else:
    for p in range(N):
     for v in range(s.stable[h],V+1):
      if s.slots[slot(h,p,v)]==v and not s.disk&bit(p,v):
       yield ('disk-pin',h,p,v),replace(s,pins=state_set(s.pins,h,pin_id(p,v)))
def check(s,actual):
 best=max(s.stable);assert allcopies(s,best),'highest stable not retained'
 for h,x in enumerate(s.pins):
  if x:
   p,v=pin_pair(x);assert s.slots[slot(h,p,v)]==v and v>=s.stable[h]
 # single holder loss retains exact highest stable; disk only complete versions.
 for alive in ([0,1],[0],[1],[]):
  mem=[v for v in range(1,V+1) if full(s,v,alive)]
  disk=[v for v in range(1,V+1) if durable(s,v)]
  chosen=max(mem) if mem else max(disk) if disk else None
  if alive:assert chosen is not None and chosen>=best
  if chosen is not None:
   parts=actual[chosen]
   assert len(parts)==N and all(isinstance(b,bytes) and b for b in parts)  # immutable oracle bytes, version label determines identity; actual replay checked separately
 return True
def bfs(actual,with_disk,max_states):
 start=initial();seen={start};q=deque([start]);edges=0;maxq=1
 while q:
  s=q.popleft();check(s,actual)
  for _,t in transitions(s,with_disk):
   edges+=1
   if t not in seen:
    seen.add(t);q.append(t)
    if len(seen)>max_states:raise RuntimeError('bounded state cap, no complete claim')
  maxq=max(maxq,len(q))
 return dict(states=len(seen),edges=edges,frontier_peak=maxq,complete=True)
def trainer():
 d=load_digits();X=np.ascontiguousarray(d.data/16,dtype='<f8');Y=d.target;rng=np.random.default_rng(17)
 hidden=64;weights=[rng.normal(0,.1,(64,hidden)),np.zeros(hidden),rng.normal(0,.1,(hidden,10)),np.zeros(10)]
 parts=weights+[np.zeros_like(p) for p in weights]*2;n=0;actual={};expected={};meta={}
 for v in range(1,4):
  body,m=pack(parts,n,rng);cut=len(body)//2
  actual[v]=(body[:cut],len(m).to_bytes(4,'little')+m+body[cut:])
  a,i,r=decode(body,m);next_state=step(a,i,r,X,Y);target,tm=pack(next_state[0],next_state[1],next_state[2]);expected[v]=(target,tm,next_state[4]);parts,n,rng=next_state[:3]
  meta[v]=dict(body_bytes=len(body),part_bytes=[len(z) for z in actual[v]],sha=[hashlib.sha256(z).hexdigest() for z in actual[v]],target=hashlib.sha256(target).hexdigest())
 def replay(v,parts):
  mlen=int.from_bytes(parts[1][:4],'little');m=parts[1][4:4+mlen];body=parts[0]+parts[1][4+mlen:];a,i,r=decode(body,m);got=step(a,i,r,X,Y)
  b,meta=pack(got[0],got[1],got[2]);assert (b,meta,got[4])==expected[v]
 for v in actual:replay(v,actual[v])
 return actual,meta,replay
def main():
 actual,meta,replay=trainer()
 mem=bfs(actual,False,250000);disk=bfs(actual,True,250000)
 random_replays=0;actions=0
 for seed in range(512):
  rng=random.Random(seed);s=initial()
  for _ in range(64):
   check(s,actual);alive=[h for h in range(H) if rng.randrange(4)!=0]
   memv=[v for v in range(1,V+1) if full(s,v,alive)];diskv=[v for v in range(1,V+1) if durable(s,v)]
   if memv or diskv:
    v=max(memv) if memv else max(diskv);parts=[]
    for p in range(N):
     if memv:assert any(s.slots[slot(h,p,v)]==v for h in alive)
     else:assert s.disk&bit(p,v)
     parts.append(actual[v][p])
    if random_replays<128:replay(v,parts)
    random_replays+=1
   opts=list(transitions(s,True))
   if not opts:break
   _,s=rng.choice(opts);actions+=1
 print(json.dumps(dict(numpy=np.__version__,actual_producer=meta,memory_bfs=mem,disk_bfs=disk,random_actions=actions,recoverable_cuts=random_replays,actual_next_step_replays=min(random_replays,128),scope='bounded abstract model, not native runtime/RDMA/formal theorem'),indent=2,sort_keys=True))
if __name__=='__main__':main()
