import argparse
from collections import OrderedDict, Counter
from itertools import islice
import hashlib
import heapq
from pathlib import Path
import random

PAGE = 16384
WINDOW = 8

def replay(seq, budget, delay, protect, charge=False):
    # Native ready pages are inserted on completion, not on first request.
    cap = (budget*PAGE) // (PAGE + (16 if charge else 0))
    ready, pending, pq = OrderedDict(), {}, []
    kinds, delays = Counter(), []
    def settle(t):
        while pq and pq[0][0] <= t:
            at, _, k = heapq.heappop(pq)
            _, aggregate = pending.pop(k)
            ready[k] = aggregate, at
            if len(ready) > cap:
                oldest = list(islice(ready, WINDOW if protect else 1))
                victim = min(oldest, key=lambda i: (ready[i][0] if at-ready[i][1] < 8*delay else 0)) if protect else oldest[0]
                del ready[victim]
            assert len(ready) <= cap
    for serial,(t,k) in enumerate(seq):
        settle(t)
        if k in ready:
            kinds['hit'] += 1
            ready.move_to_end(k)
            delays.append(0)
        elif k in pending:
            at, aggregate = pending[k]
            kinds['join'] += 1
            delta = at-t
            assert 0 < delta <= delay
            pending[k] = at, aggregate+delta
            delays.append(delta)
        else:
            kinds['miss'] += 1
            pending[k] = (t+delay, 0)
            heapq.heappush(pq,(t+delay,serial,k))
            delays.append(delay)
    ds = sorted(delays)
    assert sum(kinds.values()) == len(seq)
    return cap, kinds['hit'], kinds['join'], kinds['miss'], sum(ds)/len(ds),ds[95*(len(ds)-1)//100]

def load(path):
    by = path.read_bytes()
    assert hashlib.sha256(by).hexdigest()=='1e4c512925a1eec51fba18d0bca09e96a6cbcdf8d069a39475233983171cd400'
    p=[tuple(map(int,l.split(';'))) for l in by.decode().splitlines()]
    assert len(p)==5000 and all(p[i-1][0]<=p[i][0] for i in range(1,len(p)))
    return p

if __name__ == '__main__':
    arg=argparse.ArgumentParser()
    arg.add_argument('artifact', type=Path)
    p=arg.parse_args()
    assert replay([(0,1),(1,1),(2,1),(3,1)],16,2,False)[1:] == (2,1,1,.75,1)
    assert replay([(0,1),(1,2),(2,1)],1,1,False)[1:4] == (0,0,3)
    rng=random.Random(20261208)
    seqs = {
        'artifact':load(p.artifact),
        'unique':[(i,i) for i in range(5000)],
        'synchronous-burst':[(i//4,i//4) for i in range(5000)],
        'rotating-burst':[(i, (i//120*7+i//6)%80 if i%12<6 else 1000+i) for i in range(5000)],
        'changing-frequency':[(i,i//1000*50 + int(rng.paretovariate(1.45))%200) for i in range(5000)],
    }
    print('trace\tpages\tdelay\tpolicy\tusablePages\tready\tpending\tmiss\tmeanDelay\tp95Delay')
    for name, seq in seqs.items():
        for cap in (16,64,256):
            for force in (1,6,20):
                for namePolicy,prot,charge in (('lru',False,False),('lru-paid',False,True),('burst-cost',True,True)):
                    r=replay(seq,cap,force,prot,charge)
                    if force==1 and name!='synchronous-burst':
                        assert r[2]==0
                    print(*[name,cap,force, namePolicy, *r], sep='\t')
