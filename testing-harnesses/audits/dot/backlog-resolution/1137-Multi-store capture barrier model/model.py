"""Finite-state crash-consistency reference, no server or new native protocol.
Each participant freezes at prepare, records a fixed root, and remains frozen until
seal or expiry. A sealed root is immutable and acknowledged only after durability.
One coordinator seal broadcast occurs after all prepare acknowledgements.
"""
from collections import deque, Counter
from dataclasses import dataclass, replace

@dataclass(frozen=True)
class S:
    first: tuple = (-1,-1)
    last: tuple = (-1,-1)
    phase: tuple = (0,0) # 0 not prepared, 1 held, 2 sealed, 3 timed out
    ack: tuple = (False,False)
    seal: int = -1
    dead: bool = False
    terminal: str = ""
    tick: int = 0

def at(t,i,v):
    return t[:i]+(v,)+t[i+1:]

def moves(s,mode):
    n=s.tick+1
    if s.terminal:return
    if not s.dead:
        for i,p in enumerate(s.phase):
            if p==0 and s.seal<0:
                yield f"prepare{i}",replace(s,first=at(s.first,i,n),phase=at(s.phase,i,1),tick=n)
            if p in (1,3) and not s.ack[i]:
                yield f"receive prepare ack{i}",replace(s,ack=at(s.ack,i,True),tick=n)
            if mode=="barrier" and p==1 and s.seal>=0:
                yield f"seal{i}",replace(s,phase=at(s.phase,i,2),last=at(s.last,i,n),tick=n)
        if all(s.ack):
            if mode=="naive":
                yield "publish",replace(s,terminal="publish",tick=n)
            elif s.seal<0:
                yield "broadcast seal",replace(s,seal=n,tick=n)
            elif all(p==2 for p in s.phase):
                yield "publish",replace(s,terminal="publish",tick=n)
        yield "coordinator crash",replace(s,dead=True,tick=n)
        yield "abort",replace(s,terminal="abort",tick=n)
    else:
        yield "coordinator recover",replace(s,dead=False,tick=n)
    for i,p in enumerate(s.phase):
        if p==1:
            yield f"expire{i}",replace(s,phase=at(s.phase,i,3),last=at(s.last,i,n),tick=n)

def run(mode,depth):
    q=deque([(S(),())]); visited=set(); counts=Counter(); bad=None
    while q:
        s,h=q.popleft()
        if s in visited:continue
        visited.add(s)
        if s.terminal:
            counts[s.terminal]+=1
            if s.terminal=="publish":
                ends=tuple(s.tick if x<0 else x for x in s.last)
                overlap=max(s.first)<=min(ends)
                if not overlap:
                    counts["disjoint"]+=1
                    if bad is None:bad=h
                if mode=="barrier" and not(max(s.first)<=s.seal<=min(ends)):
                    raise AssertionError((s,h))
            continue
        if s.tick>=depth:continue
        for name,nxt in moves(s,mode):
            q.append((nxt,h+(name,)))
    print(mode,"depth",depth,"states",len(visited),"outcomes",dict(counts),"first disjoint",bad)
    if mode=="barrier":assert counts["publish"]>0 and counts["disjoint"]==0
    else:assert counts["disjoint"]>0

if __name__=="__main__":
    for d in (8,12,16):
        for mode in ("naive","barrier"):run(mode,d)
