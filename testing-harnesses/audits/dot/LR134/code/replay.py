#!/usr/bin/env python3
"""Deterministic cache-policy shadow replay, not a native cache implementation."""
import dataclasses, pathlib, os, sys, collections
BLOCK=4096
RANK=dict(S=6,P=5,R=4,L=3,F=2,D=1,E=1,N=1)
WEIGHT={
 "equal": collections.defaultdict(lambda:1),
 "encode-heavy": collections.defaultdict(lambda:2, P=50,S=16,D=4,E=3,R=7),
 "search-heavy": collections.defaultdict(lambda:2, P=12,S=80,D=5,E=6,R=10),
}
@dataclasses.dataclass
class Obj:
 kind:str
 size:int
 order:int
 stamp:int
 epoch:int
 used:int=-1
 bit:bool=False

def read(path):
 out=[];known={}; kinds={}
 for line in pathlib.Path(path).read_text().splitlines():
  if not line.startswith('L134 '):continue
  p=line.split()
  if p[1]=='epoch':
   tag=p[4].removeprefix('prefix=') if len(p)>=5 else ''
   out.append(('epoch',int(p[2]),tag))
  elif p[1]=='fin':
   out.append(('fin',p[2]=='true'))
  elif p[1]=='end':
   out.append(('end',))
  else:
   _,act,k,h,n,ok=p
   n=int(n)
   if n: known[h]=(n+BLOCK-1)//BLOCK*BLOCK
   kinds[h]=k
   out.append((act,k,h))
 if os.getenv('LR134_SIZE_STRESS')=='1':
  # Explicitly synthetic size perturbation; key order and kinds unchanged.
  for h,n in list(known.items()):
   v=int(h[:2],16)
   if v<12: known[h]=max(n,65536)
   elif v<57: known[h]=max(n,16384)
 return out,known,kinds

def replay(ev,known,cap,policy,weight,truncate):
 d={};now=0;ep=-1;total=0;tag=""
 n=collections.Counter(); by=collections.Counter()
 marked=any(e[0]=='fin' for e in ev)
 def mark(h):
  o=d[h];first=o.used!=ep
  o.used=ep;o.bit=True
  # Count a native persistent timestamp write. Bit/FIFO alternatives
  # still need a first mark per epoch to protect against earlier passes.
  if policy=='lru' or first:
   n['timestamp_writes']+=1
   o.stamp=now
 def admit(k,h):
  nonlocal total
  if h in d: return
  size=known.get(h,0)
  if not size or size>cap:
   n['unknown_or_too_large']+=1;return
  need=max(0,total+size-cap)
  if need:
   rank=RANK.get(k,0)
   cand=[v for v,o in d.items() if o.epoch!=ep and o.used!=ep and RANK.get(o.kind,0)<rank]
   if policy in ('lru','first'):
    cand.sort(key=lambda v:(d[v].stamp,v))
   elif policy=='second':
    # Approximate a bounded second chance within the eligible set.
    # Used bits live only in the model; persisted representation TBD.
    cand.sort(key=lambda v:(d[v].bit,d[v].order,v))
   else:
    cand.sort(key=lambda v:(weight[d[v].kind]/d[v].size,d[v].stamp,v))
   victims=[];freed=0
   for v in cand:
    victims.append(v);freed+=d[v].size
    if freed>=need:break
   if freed<need:
    n['refused']+=1;return
   for v in victims:
    total-=d.pop(v).size;n['evictions']+=1
  d[h]=Obj(k,size,now,now,ep,ep);total+=size
  n['writes']+=1;n['write_bytes']+=size
  assert total<=cap
 def clean(done):
  nonlocal total
  if truncate and done:
   for k in [k for k,v in d.items() if v.used!=ep]:
    total-=d.pop(k).size;n['finish_evictions']+=1
 for e in ev:
  now+=1
  if e[0]=='epoch':
   _,ep,tag=e;continue
  if e[0]=='fin':
   clean(e[1]);continue
  if e[0]=='end':
   if not marked: clean(tag=='')
   continue
  act,k,h=e
  if act=='t':
   if h in d: mark(h)
   else:n['missed_touch']+=1
   continue
  if act=='p':
   admit(k,h);continue
  n['reads']+=1;n['weight_total']+=weight[k]
  by[(k,'total')]+=1
  if h in d:
   n['hits']+=1;n['weighted_hits']+=weight[k];by[(k,'hit')]+=1
   mark(h)
  else:
   n['misses']+=1;by[(k,'miss')]+=1
   # Counterfactual misses rebuild a value only if its native file was
   # observed somewhere in this trace. Entry cost is a declared model.
   admit(k,h)
 n.update(objects=len(d),resident_bytes=total)
 return n,by

def main():
 print('trace,budget_kib,scope_sweep,weights,policy,reads,hits,weighted_hit_frac,writes,blocks_written,timestamp_writes,refused,finish_evictions,P_hits,D_hits,S_hits')
 for path in sys.argv[1:]:
  ev,known,_=read(path)
  if len(known)<12:raise ValueError('trace did not observe useful native keys: '+path)
  for kb in [128,256,512,1024,4096]:
   for scope in [0,1]:
    for name,w in WEIGHT.items():
     for pol in ['lru','first','second','value']:
      n,b=replay(ev,known,kb*1024,pol,w,scope)
      vals=[pathlib.Path(path).stem,kb,scope,name,pol,n['reads'],n['hits'],round(n['weighted_hits']/max(1,n['weight_total']),6),n['writes'],n['write_bytes']//BLOCK,n['timestamp_writes'],n['refused'],n['finish_evictions'],b['P','hit'],b['D','hit'],b['S','hit']]
      print(','.join(map(str,vals)))
if __name__=='__main__':main()
