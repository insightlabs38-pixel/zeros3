"""Finite audit of provenance binding and owned/borrowed read buffers."""
from collections import deque,Counter
from dataclasses import dataclass,replace
import csv
import sys

OPS=('want-A','want-B','cas-A','cas-B','direct-A','direct-B','reuse-A','reuse-B','detach')
POLICIES=('always-hash','exact-receipt','source-only','receipt-key-only','receipt-byte-epoch-only','remembered-any-read')

@dataclass(frozen=True)
class State:
    wanted: str='A'
    data: str=''
    generation: int=0
    owned: bool=False
    route: str=''
    receipt: str=''
    stamp: int=-1

def transition(s,op):
    if op.startswith('want-'):
        return replace(s,wanted=op[-1])
    if op=='detach':
        # A copy of the currently observed bytes keeps the same generation.
        # A receipt already invalidated by overwriting remains invalid.
        if not s.data:return s
        return replace(s,owned=True)
    if op.startswith('reuse-'):
        # A borrowed read points into request scratch; another read can
        # overwrite it. A true owned read cannot be changed by this event.
        if s.owned or not s.data:return s
        return replace(s,data=op[-1],generation=s.generation+1)
    if op.startswith('cas-'):
        x=op[-1]
        if x!=s.wanted:
            # Failed CAS produces no bytes or authenticated success.
            return State(wanted=s.wanted,generation=s.generation+1)
        return replace(s,data=x,generation=s.generation+1,owned=False,route='cas',receipt=x,stamp=s.generation+1)
    return replace(s,data=op[-1],generation=s.generation+1,owned=True,route='direct',receipt='',stamp=-1)

def decide(policy,s):
    if not s.data:return False,False
    matches=s.data==s.wanted
    if policy=='always-hash':return matches,False
    if policy=='exact-receipt':omit=(s.receipt==s.wanted and s.stamp==s.generation)
    elif policy=='source-only':omit=(s.route=='cas')
    elif policy=='receipt-key-only':omit=(s.receipt==s.wanted)
    elif policy=='receipt-byte-epoch-only':omit=(s.receipt!='' and s.stamp==s.generation)
    else:omit=(s.route in ('cas','direct'))
    return (True if omit else matches),omit

def replay(depth):
    start=State()
    seen={start:()}
    pending=deque([start])
    out={k:Counter() for k in POLICIES}
    example={}
    transitions=0
    while pending:
        s=pending.popleft();path=seen[s]
        if s.data:
            for k in POLICIES:
                ok,skip=decide(k,s)
                c=out[k];c['nonempty']+=1
                c['accepted']+=int(ok)
                c['hash_omitted']+=int(skip)
                if ok and s.data!=s.wanted:
                    c['incorrect']+=1;example.setdefault(k,path)
        if len(path)==depth:continue
        for op in OPS:
            ns=transition(s,op);transitions+=1
            if ns not in seen:
                seen[ns]=(*path,op);pending.append(ns)
    assert out['always-hash']['incorrect']==0 and out['exact-receipt']['incorrect']==0
    assert out['always-hash']['accepted']==out['exact-receipt']['accepted']
    return out,example,len(seen),transitions

if __name__=='__main__':
    w=csv.writer(sys.stdout,lineterminator='\n')
    cols=('nonempty','accepted','hash_omitted','incorrect')
    w.writerow(('depth','visited','transitions','strategy',*cols))
    for depth in (5,9,14):
        out,ex,n,tr=replay(depth)
        for k,c in out.items():
            w.writerow((depth,n,tr,k,*(c[x] for x in cols)))
        for k,p in sorted(ex.items()):print(depth,k,' -> '.join(p),file=sys.stderr)
