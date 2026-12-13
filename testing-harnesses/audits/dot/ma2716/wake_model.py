#!/usr/bin/env python3
"""Finite-state liveness model: disjoint reader and dispatcher wakeups."""
from collections import deque
from itertools import product

GO, WAIT, EXIT = -1, -2, -3

def choices(which, workers, sleeping, kind):
    """All distinct effects of waking one arbitrary waiter."""
    ids = [i for i,x in enumerate(workers) if x==WAIT]
    wake_readers = which == 'shared-signal' or kind == 'slot'
    wake_dispatch = sleeping and (which == 'shared-signal' or kind == 'read')
    ready = []
    if wake_readers:
        for i in ids:
            a = list(workers)
            a[i] = GO
            ready.append((tuple(sorted(a)),sleeping))
    if wake_dispatch:
        ready.append((workers,False))
    return set(ready) or {(workers,sleeping)}

def moves(which, state, n, window):
    claim, use, ready, blocked, workers = state
    for i,x in enumerate(workers):
        if x == GO:
            a = list(workers)
            if claim == n:
                a[i] = EXIT
                yield (*state[:4],tuple(sorted(a)))
            elif claim - use >= window:
                a[i] = WAIT
                yield (*state[:4],tuple(sorted(a)))
            else:
                a[i] = claim
                yield (claim+1,use,ready,blocked,tuple(sorted(a)))
        elif x >= 0:
            a = list(workers)
            a[i] = GO
            for w,d in choices(which,tuple(sorted(a)),blocked,'read'):
                yield (claim,use,ready|(1<<x),d,w)
    if not blocked:
        if ready & (1<<use):
            for w,d in choices(which,workers,False,'slot'):
                yield (claim,use+1,ready&~(1<<use),d,w)
        else:
            yield (claim,use,ready,True,workers)

def check(which,n,k,window):
    start = (0,0,0,False,(GO,)*k)
    q = deque([start])
    parent = {start:None}
    while q:
        state=q.popleft()
        claim,use,_,_,_=state
        assert 0 <= claim-use <= window
        if use==n:
            continue
        succ=set(moves(which,state,n,window))
        if not succ:
            path=[]
            while state is not None:
                path.append(state)
                state=parent[state]
            return (len(parent),path[::-1])
        for s in sorted(succ):
            if s not in parent:
                parent[s]=state
                q.append(s)
    return (len(parent),None)

def main():
    total=0
    param=list(product(range(1,9),range(1,5),range(1,9)))
    for n,k,w in param:
        num,error=check('split',n,k,w)
        assert error is None,(n,k,w,error)
        total+=num
    print('split cases',len(param),'reachable states',total,'deadlocks',0)
    n,k,w=5,2,4
    _,error=check('shared-signal',n,k,w)
    assert error is not None, 'test the real two-slots-per-worker control'
    print('shared-signal counterexample',(n,k,w),error)

if __name__=='__main__':
    main()
