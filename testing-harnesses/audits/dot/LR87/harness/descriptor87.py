#!/usr/bin/env python3
"""Synthetic descriptor-open replay. Open scores are counts, not time."""
from collections import OrderedDict, deque
import random

def replay(ids,capacity,policy):
    cache=OrderedDict()
    history=deque(maxlen=8)
    opened=0
    for k in ids:
        if k in cache:
            if policy=="lru":cache.move_to_end(k)
            if policy=="window-admit":cache[k]=True
        else:
            opened+=1
            if len(cache)>=capacity:
                if policy=="window-admit":
                    old=next((a for a,reused in cache.items() if not reused),next(iter(cache)))
                    del cache[old]
                else:cache.popitem(last=False)
            cache[k]=(policy=="window-admit" and k in history)
        history.append(k)
        assert len(cache)<=capacity
    return opened

def fixture(kind,seed):
    r=random.Random(seed)
    n=384
    if kind=="one": return [0]*n
    if kind=="grouped": return [i//96 for i in range(n)]
    if kind=="alternating2":return [i%2 for i in range(n)]
    if kind=="alternating4":return [i%4 for i in range(n)]
    if kind=="sequential-small-packs":return [i//4 for i in range(n)]
    if kind=="random8":return [r.randrange(8) for _ in range(n)]
    if kind=="phase-skew":
        out=[]
        for j in range(n//32):
            hot=[j//3,j//3+1]
            out.extend(r.choice(hot) if r.random()<0.9 else r.randrange(16) for _ in range(32))
        return out
    if kind=="scan-interrupt":
        return [i%2 if i%32<22 else 16+i for i in range(n)]
    raise ValueError(kind)

def sessions(ids,workers,block,window):
    for start in range(0,len(ids),window):
        part=ids[start:start+window]
        stream=[[] for _ in range(workers)]
        for j in range(0,len(part),block):
            stream[(j//block)%workers].extend(part[j:j+block])
        yield stream

def selftest():
    for mode in ("fifo","lru","window-admit"):
        assert replay([1,1,1],1,mode)==1
        assert replay([1,2,1,2],1,mode)==4
        assert replay([1,2,1,2],2,mode)==2
        assert replay([1,2,3,4]*5,4,mode)==4
    a=list(sessions(list(range(16)),2,2,8))
    assert a==[[[0,1,4,5],[2,3,6,7]],[[8,9,12,13],[10,11,14,15]]]

if __name__=="__main__":
    selftest()
    print("shape\tseed\tworkers\tblock\twindow\tcapacity\tpolicy\topens\tmax_slots")
    for kind in ("one","grouped","alternating2","alternating4","sequential-small-packs","random8","phase-skew","scan-interrupt"):
        for seed in (734,92,816,7724,314159):
            for workers,block,window in ((2,1,64),(2,1,16),(4,1,64),(2,32,384)):
                epochs=list(sessions(fixture(kind,seed),workers,block,window))
                for cap in (1,2,4):
                    for mode in ("lru","fifo","window-admit"):
                        total=sum(replay(ids,cap,mode) for e in epochs for ids in e if ids)
                        print(kind,seed,workers,block,window,cap,mode,total,workers*cap,sep="\t")
