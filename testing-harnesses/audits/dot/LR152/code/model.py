"""Exhaustive metadata-only model: current locator versus reader address."""
from collections import deque
from dataclasses import dataclass
import argparse

@dataclass(frozen=True)
class State:
    allocated: int
    current: tuple
    roots: int
    readers: tuple

ROOTS = (1, 2, 3)  # A, B, A+B
INIT = State(0, (-1, -1), 0, ())

def bits(mask):
    while mask:
        k=(mask&-mask).bit_length()-1
        yield k
        mask-=1<<k

def active_digests(s):
    m=0
    for i in bits(s.roots):
        m|=ROOTS[i]
    return m

def current_for(s, mask):
    m=0
    for d in bits(mask):
        v=s.current[d]
        if v<0 or not (s.allocated>>v)&1:
            return None
        m|=1<<v
    return m

def pinned(s):
    m=0
    for r in s.readers:
        m|=r
    return m

def missing(s):
    return current_for(s,active_digests(s)) is None or bool(pinned(s)&~s.allocated)

def possible(s, nslot, policy):
    logical=active_digests(s)
    currents=current_for(s,logical)
    assert currents is not None
    old=pinned(s)
    for d in range(2):
        for loc in range(d*nslot,(d+1)*nslot):
            if (s.allocated>>loc)&1:
                continue
            current=list(s.current);current[d]=loc
            label='write' if s.current[d]<0 else 'relocate'
            yield (f"{label} d{d} at p{loc}",
                   State(s.allocated|(1<<loc),tuple(current),s.roots,s.readers))
    for i,rr in enumerate(ROOTS):
        if (s.roots>>i)&1:
            yield (f"expire root {rr}",State(s.allocated,s.current,s.roots&~(1<<i),s.readers))
            if len(s.readers)<2:
                v=current_for(s,rr)
                if v is not None:
                    yield (f"open root {rr} at {list(bits(v))}",
                           State(s.allocated,s.current,s.roots,tuple(sorted((*s.readers,v)))))
        elif current_for(s,rr) is not None:
            yield (f"publish root {rr}",State(s.allocated,s.current,s.roots|(1<<i),s.readers))
    for i,v in enumerate(s.readers):
        yield (f"close reader {list(bits(v))}",
               State(s.allocated,s.current,s.roots,s.readers[:i]+s.readers[i+1:]))
    exact=currents|old
    if policy=='address':
        protect=exact
    elif policy=='root-only':
        protect=currents
    elif policy=='retarget':
        protect=currents
        for loc in bits(old):
            v=s.current[loc//nslot]
            if v>=0:
                protect|=1<<v
    elif policy=='digest':
        on=logical
        for v in bits(old):
            on|=1<<(v//nslot)
        protect=0
        for d in bits(on):
            protect|=((1<<nslot)-1)<<(d*nslot)
    elif policy=='offline':
        protect=s.allocated if s.readers else currents
    else:
        raise ValueError(policy)
    excess=s.allocated&protect&~exact
    if excess:
        yield ('would retain', excess)
    reclaimed=s.allocated&~protect
    if reclaimed:
        v=tuple(x if x>=0 and not ((reclaimed>>x)&1) else -1 for x in s.current)
        yield (f"reclaim physical {list(bits(reclaimed))}",
               State(s.allocated&~reclaimed,v,s.roots,s.readers))

def explore(depth,nslot,policy):
    trace={INIT:()}
    todo=deque([(INIT,0)])
    unsafe=extra=edges=0
    first=None
    while todo:
        old,dep=todo.popleft()
        if dep>=depth:
            continue
        for label,s in possible(old,nslot,policy):
            if label=='would retain':
                extra+=s.bit_count()
                continue
            edges+=1
            if missing(s):
                unsafe+=1
                if first is None:
                    first=trace[old]+(label,)
                continue
            if s not in trace:
                trace[s]=trace[old]+(label,)
                todo.append((s,dep+1))
    return len(trace),edges,unsafe,extra,first

def main():
    p=argparse.ArgumentParser()
    p.add_argument('--depth',type=int,default=10)
    a=p.parse_args()
    for slots in (2,3):
        for policy in ('offline','address','digest','root-only','retarget'):
            n,e,b,x,trace=explore(a.depth,slots,policy)
            print(f'LR152 slots={slots} depth={a.depth} policy={policy} states={n} edges={e} unsafe={b} extra_slots={x}')
            if trace:
                print('LR152_CEX '+policy+' '+' -> '.join(trace))
            if policy in ('address','digest','offline'):
                assert b==0
            if a.depth>=7 and policy in ('root-only','retarget'):
                assert b>0
if __name__=='__main__':
    main()
