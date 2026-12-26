"""Finite-state local model of exact prepared capture decision visibility.
No network, no native ZeroS3 modifications. Three participants; all states are
durable except current connectivity. A fixed transaction owns its target roots.
"""
from collections import deque, Counter
from dataclasses import dataclass
from itertools import product
# participant states: O old/eligible, X old/changed (refuse), P prepared,
# A aborted (old preserved), B aborted with old cut unproven, I installed (new head).
N=3
@dataclass(frozen=True)
class State:
    decision: str
    parts: tuple[str,...]
    coordinator: bool
    links: int
def replace(s,i,x):
    a=list(s.parts);a[i]=x
    return State(s.decision,tuple(a),s.coordinator,s.links)
def transitions(s):
    yield "coordinator link flip",State(s.decision,s.parts,not s.coordinator,s.links)
    for i in range(N):
        yield f"participant {i} link flip",State(s.decision,s.parts,s.coordinator,s.links^(1<<i))
        if not s.links&(1<<i):continue
        p=s.parts[i]
        if s.decision=="U":
            if p=="O":
                yield f"prepare {i}",replace(s,i,"P")
                yield f"ordinary local drift {i}",replace(s,i,"X")
            # prepared target is fenced; no unilateral timeout abort,
            # no independent write to that target.
        elif s.decision=="C" and s.coordinator and p=="P":
            yield f"install exact decision {i}",replace(s,i,"I")
        elif s.decision=="A" and s.coordinator and p in "OPX":
            yield f"apply abort receipt {i}",replace(s,i,"B" if p=="X" else "A")
    if s.coordinator and s.decision=="U":
        yield "durable abort",State("A",s.parts,s.coordinator,s.links)
        if all(p=="P" for p in s.parts):
            yield "durable commit",State("C",s.parts,s.coordinator,s.links)
def reader(s):
    # This API is a generation-bound coherent read of one fixed transaction,
    # not arbitrary independent reads. It authenticates the durable decision
    # and exact generations, and returns nothing if a required root is absent.
    if not s.coordinator or s.links!=(1<<N)-1:return None
    if s.decision=="C":
        if not all(p in "PI" for p in s.parts):return None
        return ("new",)*N
    # Under undecided/abort, a participant's independent drift is not a
    # member of the requested old cut. Old exact versions must still be
    # retained, otherwise this API must refuse.
    if any(p in "XB" for p in s.parts):return None
    return ("old",)*N
def check(s):
    assert not (s.decision=="C" and any(p not in "PI" for p in s.parts))
    assert not (s.decision!="C" and "I" in s.parts)
    assert not (s.decision=="A" and "I" in s.parts)
    out=reader(s)
    if out is not None:
        assert len(set(out))==1
        assert out[0]==("new" if s.decision=="C" else "old")
    return out
def main():
    start=State("U",("O",)*N,True,(1<<N)-1)
    todo=deque([start]);seen={start};edge=0;stats=Counter();mixed=None;prev={}
    while todo:
        s=todo.popleft();out=check(s)
        stats[(s.decision,"readable" if out else "unavailable")]+=1
        head=tuple("new" if p=="I" else "old" for p in s.parts)
        if len(set(head))>1:
            stats["mixed physical heads"]+=1
            if mixed is None and out==("new",)*N:mixed=s
        for label,t in transitions(s):
            edge+=1
            if t not in seen:seen.add(t);prev[t]=(s,label);todo.append(t)
    assert mixed
    trail=[]
    q=mixed
    while q!=start:q,label=prev[q];trail.append(label)
    print(f"participants={N} reachable_states={len(seen)} transitions={edge}")
    for k,v in sorted(stats.items(),key=lambda kv:str(kv[0])):print(k,v)
    print("mixed ordinary-head counterexample:",list(reversed(trail)))
    print("coherent decision-gated read:",reader(mixed))
    # Separate availability algebra only; no consensus implementation.
    for n,q in [(1,1),(3,2),(5,3)]:
        masks=list(product([False,True],repeat=n))
        print(f"decision_replicas={n} quorum={q} availability_masks={sum(sum(m)>=q for m in masks)}/{len(masks)}")
if __name__=="__main__":main()
