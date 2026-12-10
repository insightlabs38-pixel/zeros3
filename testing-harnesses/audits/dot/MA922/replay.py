from collections import OrderedDict
from random import Random
from statistics import median

def inventory(seed,n):
    r=Random(seed)
    # Lab capacity ranges inspired by MA912; these are synthetic cache entries.
    return [(80_000 + 4096*r.randrange(1,17), 32768 + 8192*r.randrange(1,5)) for _ in range(n)]
def trace(kind,seed,n,steps):
    r=Random(seed)
    for k in range(steps):
        if kind=='body':yield r.randrange(24),False
        elif kind=='repeat':yield (r.randrange(5) if k%4==0 else r.randrange(7,39)), k%4==0
        elif kind=='sweep':yield ((k//5)%n if k%5==0 else r.randrange(24)), k%5==0
        elif kind=='shift':
            off=(k//384)*7%n
            yield ((off+(r.randrange(6) if k%4==0 else 10+r.randrange(29)))%n),k%4==0
        else:
            q=r.randrange(n)
            yield q, r.randrange(8)==0

def run(sizes,ops,budget,policy):
    base=OrderedDict()
    idx=OrderedDict()
    seen=OrderedDict()
    b=i=history=0
    bmiss=imiss=hitB=hitI=bodyMissBytes=idxMissBytes=0
    evB=evI=0
    # Admission sketch stores up to 128 independent IDs. Charged conservatively.
    if policy in ('two','split-two'): history=128*64
    split=policy in ('split','split-two')
    def drop_index(j):
        nonlocal i,evI
        i-=idx.pop(j)
        evI+=1
    def reclaim():
        nonlocal b,evB
        while b+i+history>budget:
            if idx and policy!='joint' and not split:
                drop_index(next(iter(idx)))
            else:
                key,x=base.popitem(last=False)
                b-=x;evB+=1
                if key in idx and not split:drop_index(key)
    for step,(j,wants_i) in enumerate(ops):
        if j in base:
            if step>=512:hitB+=1
        else:
            size,ix=sizes[j]
            if step>=512:bmiss+=1;bodyMissBytes+=size
            base[j]=size;b+=size;reclaim()
        if wants_i:
            if j in idx:
                if step>=512:hitI+=1
            else:
                if step>=512:imiss+=1;idxMissBytes+=sizes[j][1]
                promote=policy not in ('two','split-two') or step-seen.get(j,-100_000)<128
                if promote and j in base:
                    cost=sizes[j][1]
                    if policy in ('ceiling','two','split','split-two'):
                        while idx and i+cost>budget//4:drop_index(next(iter(idx)))
                        if i+cost<=budget//4:idx[j]=cost;i+=cost
                    else:idx[j]=cost;i+=cost
                    reclaim()
            if policy in ('two','split-two'):
                seen[j]=step;seen.move_to_end(j)
                if len(seen)>128:seen.popitem(last=False)
        assert b+i+history<=budget
        assert split or j not in idx or j in base
    assert split or set(idx)<=set(base)
    return (bmiss, imiss, bodyMissBytes, idxMissBytes, evB,evI,hitB,hitI)

if __name__=='__main__':
    for budget in (2<<20,4<<20,6<<20):
        for lane in ('body','repeat','sweep','shift','uniform'):
            data={}
            for policy in ('joint','memo-first','ceiling','two','split','split-two'):
                rows=[run(inventory(s,96),trace(lane,100+s,96,12000),budget,policy) for s in range(7)]
                data[policy]=tuple(int(median(x[j] for x in rows)) for j in range(len(rows[0])))
            print(budget,lane,'base misses / idx misses / base bytes / idx bytes / evB / evI / hitB / hitI',data)
