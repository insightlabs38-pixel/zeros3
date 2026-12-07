#!/usr/bin/env python3
"""Enumerate successful application steps plus optional persisted subsets.
Requires a durable journal root to name both durable manifest and chunk.
Not a model of Storage hardware, torn internal frames, or application faults.
"""
from collections import deque

C,B,N,J=1,2,4,8
ALL=C|B|N|J
PUBS={
 "serial": (("C",C),("!C",C),("B",B),("!B",B),("N",N),("!N",N),("J",J),("!J",J),("Ack",0)),
 "one-encoding": (("C",C),("!C",C),("B",B),("!B",B),("N",N),("!N",N),("J",J),("!J",J),("Ack",0)),
 "overlap-before-root": (("C",C),("B",B),("!C",C),("!B",B),("N",N),("!N",N),("J",J),("!J",J),("Ack",0)),
 "no-chunk-barrier": (("C",C),("B",B),("!B",B),("N",N),("!N",N),("J",J),("!J",J),("Ack",0)),
 "no-file-barrier": (("C",C),("!C",C),("B",B),("N",N),("!N",N),("J",J),("!J",J),("Ack",0)),
 "no-directory-barrier": (("C",C),("!C",C),("B",B),("!B",B),("N",N),("J",J),("!J",J),("Ack",0)),
 "ack-before-journal-barrier": (("C",C),("!C",C),("B",B),("!B",B),("N",N),("!N",N),("J",J),("Ack",0),("!J",J)),
 "early-root-same-barrier": (("C",C),("B",B),("N",N),("J",J),("!all",ALL),("Ack",0)),
 "atomic-recovery-receipt": (("!atomic",ALL),("Ack",0)),
}
def actions(st,ops):
 phase,pending,disk,acked=st
 if phase<len(ops):
  op,mask=ops[phase]
  if op=="Ack":
   yield op,(phase+1,pending,disk,True)
  elif op=="!atomic":
   yield op,(phase+1,pending,disk|mask,acked)
  elif op.startswith("!"):
   assert mask & pending == mask
   yield op,(phase+1,pending,disk|mask,acked)
  else:
   yield op,(phase+1,pending|mask,disk,acked)
 for mask in (C,B,N,J):
  if pending & mask and not disk & mask:
   yield "optional-"+str(mask),(phase,pending,disk|mask,acked)

def solo(ops):
 root=(0,0,0,False)
 seen={root:()}
 to=deque([root])
 bad={}
 counts=[0,0]
 while to:
  st=to.popleft()
  phase,pending,disk,acked=st
  if disk & J and disk != ALL:
   counts[0]+=1;bad.setdefault("incomplete-visible-root",seen[st])
  if acked and disk != ALL:
   counts[1]+=1;bad.setdefault("lost-ack",seen[st])
  for event,nxt in actions(st,ops):
   if nxt not in seen:
    seen[nxt]=seen[st]+(event,)
    to.append(nxt)
 return len(seen),counts,bad

# Directory round. Two callers, each rename must precede join. The fsync's
# persistence cut can occur before its return. A late join policy must not
# hand a successful result to a name absent at the cut.
def dir_actions(st,late):
 renamed,joined,cut,done,durable=st
 if done: return
 for mask in (1,2):
  if not renamed&mask:
   yield "rename-"+str(mask),(renamed|mask,joined,cut,done,durable)
  if renamed&mask and not joined&mask and (not cut or late):
   yield "join-"+str(mask),(renamed,joined|mask,cut,done,durable)
 if not cut and joined:
  yield "fsync-cut",(renamed,joined,True,done,renamed)
 if cut:
  yield "round-success",(renamed,joined,cut,True,durable)
def directory(late):
 root=(0,0,False,False,0)
 seen={root:()}
 to=deque([root])
 bad=[]
 while to:
  st=to.popleft()
  _,j,_,done,d=st
  if done and j&~d: bad.append(seen[st])
  for action,nxt in dir_actions(st,late):
   if nxt not in seen:
    seen[nxt]=seen[st]+(action,);to.append(nxt)
 return len(seen),bad

if __name__=="__main__":
 print("policy,states,incomplete_roots,lost_ack")
 for name,ops in PUBS.items():
  n,c,b=solo(ops)
  print(name,n,*c,sep=",")
  print(f"# {name} witnesses {b}")
  if name in {"serial","one-encoding","overlap-before-root","atomic-recovery-receipt"}: assert c==[0,0]
 for late in (False,True):
  n,b=directory(late)
  print("directory-late="+str(late),n,len(b))
  if b: print("  witness:",min(b,key=len))
  assert (not b)==(not late)
