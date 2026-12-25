"""Finite crash/retry extension of 1137. Abstract state, entire reachable graph."""
from dataclasses import dataclass,replace
from collections import deque,Counter
@dataclass(frozen=True)
class S:
 phase:tuple
 prep:int=0
 ack:int=0
 intent:bool=False
 first:int=-1  # bits of participants actually held at first send
 sealed_first:int=0 # bits whose current root is the one held then
 dead:bool=False
 def set(self,i,p):return replace(self,phase=self.phase[:i]+(p,)+self.phase[i+1:])

def run(n,allow_reprepare):
 allbits=(1<<n)-1
 start=S((0,)*n)
 q=deque([start]);done={start};parents={};count=Counter();bad=None;bad_actual=None
 while q:
  s=q.popleft()
  if not s.dead and s.ack==allbits:
   count['publishable']+=1
   if s.first!=allbits or s.sealed_first!=allbits:
    count['invalid_first_barrier']+=1
    if bad is None:bad=s
   # Under monotonic states, both the first barrier and each sealed root remain valid.
   continue
  moves=[]
  if not s.dead:
   for i,p in enumerate(s.phase):
    flag=1<<i
    if (p==0 and not s.intent) or (allow_reprepare and p==3):
     moves.append((f'prepare {i}',s.set(i,1)))
    if p!=0 and not s.prep&flag:moves.append((f'prepare ack {i}',replace(s,prep=s.prep|flag)))
    if p==2 and not s.ack&flag:moves.append((f'seal ack {i}',replace(s,ack=s.ack|flag)))
   if s.prep==allbits and not s.intent:moves.append(('durable barrier intent',replace(s,intent=True)))
   if s.intent and s.first<0:
    mask=sum(1<<i for i,p in enumerate(s.phase) if p==1)
    moves.append(('first seal send',replace(s,first=mask,sealed_first=mask)))
   # Retry send after first send is observationally idempotent at this abstraction.
   moves.append(('coordinator crash',replace(s,dead=True)))
  else:moves.append(('coordinator recover',replace(s,dead=False)))
  for i,p in enumerate(s.phase):
   flag=1<<i
   if p==1:
    # Either expiry or a participant crash before seal invalidates the old operation hold.
    moves.append((f'expiry or crash {i}',replace(s.set(i,3),sealed_first=s.sealed_first&~flag)))
    if s.first>=0:
     # Seal delivery may happen after coordinator failure. Durable sealed state survives restart.
     moves.append((f'seal durable {i}',s.set(i,2)))
  for action,x in moves:
   if x not in done:done.add(x);parents[x]=(s,action);q.append(x)
 history=[]
 if bad is not None:
  cur=bad
  while cur in parents:
   cur,a=parents[cur];history.append(a)
  history.reverse()
 print('participants',n,'same-operation-reprepare',allow_reprepare,'states',len(done),'outcomes',dict(count),'first_invalid',history or None)
 assert count['publishable']>0
 if allow_reprepare:assert count['invalid_first_barrier']>0
 else:assert count['invalid_first_barrier']==0
if __name__=='__main__':
 for n in (2,3,4):
  for mode in (False,True):run(n,mode)
