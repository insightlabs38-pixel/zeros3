#!/usr/bin/env python3
"""Compare exact same-capture authority byte accounting operations, not elapsed time."""
from collections import Counter
from hashlib import sha256
from heapq import merge
import itertools,json,random
def model(total, live_n, orphan_n, missing=0, repeated=0, seed=1):
    rng=random.Random(seed)
    ids=[sha256(f"{seed}/{x}".encode()).digest()for x in range(total+missing)]
    present=sorted(ids[:total])
    sizes={d:rng.randrange(46,524289) for d in ids}
    idx=ids[:total].copy();rng.shuffle(idx)
    live=sorted(idx[:live_n]+ids[total:total+missing//2])
    orphan=sorted(idx[live_n:live_n+orphan_n]+ids[total+missing//2:]+live[:repeated])
    def capture(single):
        counts=Counter()
        def lookup(k):
            counts[k]+=1
            return sizes[k]
        xs=(present,live,orphan)
        if not single:return tuple(sum(lookup(k)for k in x)for x in xs),counts
        queues=[((k,j)for k,j in zip(order,itertools.repeat(i)))for i,order in enumerate(xs)]
        nums=[0,0,0]
        seen=None
        for k,z in merge(*queues):
            if k!=seen:
                seen=k
                n=lookup(k)
            nums[z]+=n
        return tuple(nums),counts
    a,p=capture(False);b,q=capture(True)
    assert a==b and set(p)==set(q) and len(q)==sum(q.values())
    return {"records":total,"live":len(live),"orphan":len(orphan),
        "stock_queries":sum(p.values()),"coherent_capture_queries":sum(q.values()),
        "ratio":sum(q.values())/sum(p.values()),"reports_match":True}
out={
 "dense8192":model(8192,8192,0),
 "retire_all6144":model(6144,5120,1024),
 "narrow48":model(48,48,0),
 "subset100k":model(100000,20000,8000),
 "absent_and_shared_categories":model(6144,5120,1024,12,6),
 "randomized": []
}
for seed in range(1,41):
    out["randomized"].append(model(128,seed,seed*2,8,seed,seed))
print(json.dumps(out,indent=2))
