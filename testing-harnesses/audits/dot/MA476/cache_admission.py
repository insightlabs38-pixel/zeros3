#!/usr/bin/env python3
"""Compare FIFO cache admission under distinct synthetic read-reuse distributions."""
import bisect
import collections
import json
import random
import itertools

# physical-store ABBA medians/sums; miss surcharge measured in isolated native range bench
DATA = {
  128: dict(base_alloc=419961, hot_alloc=310353, miss_alloc=18976,
            base_ns=205260, hot_ns=131872, miss_ns=10165, charge=126556),
 1024: dict(base_alloc=1265839,hot_alloc=394092, miss_alloc=115233,
            base_ns=608512, hot_ns=120122, miss_ns=98278, charge=863372),
}

def generate(m, n=8192):
    r=random.Random(476)
    if m=="scan":return list(range(n))
    if m=="random-large":return [r.randrange(4096) for _ in range(n)]
    if m=="twice-then-expire":return [x for x in range(n//2) for _ in range(2)]
    if m=="four-then-expire":return [x for x in range(n//4) for _ in range(4)]
    if m=="steady-zipf":
        keys=range(768)
        c=list(itertools.accumulate(1/(1+k)**1.1 for k in keys))
        return [bisect.bisect_left(c,r.random()*c[-1]) for _ in range(n)]
    if m=="hot-plus-scan":
        return [r.randrange(16) if r.random()<0.2 else n+k for k in range(n)]
    if m=="restart-sweeps":
        return [base+q for base in range(0,n//2,256) for q in list(range(256))*2]
    raise ValueError(m)

def replay(trace,panel,budget,policy):
    cache=collections.OrderedDict()
    probation=[None]*256
    refs=[p for p in DATA]
    resident=hit=admit=skips=evict=0
    baseline_alloc=baseline_ns=alloc=ns=0
    for k in trace:
        # Panels stay frozen. Mixed alternates width by shape-specific object identity.
        item=DATA[panel if panel!="mixed" else refs[k%2]]
        charge=item["charge"]
        baseline_alloc+=item["base_alloc"];baseline_ns+=item["base_ns"]
        if k in cache:
            hit+=1
            alloc+=item["hot_alloc"];ns+=item["hot_ns"]
            continue
        alloc+=item["base_alloc"];ns+=item["base_ns"]
        slot=(k*2654435761)%len(probation)
        if charge>budget or policy=="second-hit" and probation[slot]!=k:
            probation[slot]=k
            skips+=1
            continue
        probation[slot]=None
        admit+=1
        alloc+=item["miss_alloc"];ns+=item["miss_ns"]
        while cache and resident+charge>budget:
            _,removed=cache.popitem(last=False)
            resident-=removed
            evict+=1
        cache[k]=charge;resident+=charge
        assert resident<=budget
    assert hit+admit+skips==len(trace)
    return dict(hits=hit, admissions=admit, bypassed=skips,evictions=evict,
      baseline_alloc=baseline_alloc,alloc=alloc,baseline_ns=baseline_ns,ns=ns)

def main():
    for mode in ("scan","random-large","twice-then-expire","four-then-expire","steady-zipf","hot-plus-scan","restart-sweeps"):
        trace=generate(mode)
        for panel in (128,1024,"mixed"):
            for cap in (1,4,24,96):
                for policy in ("eager","second-hit"):
                    row=replay(trace,panel,cap<<20,policy)
                    print(json.dumps(dict(workload=mode,reads=len(trace),panel=panel,cap_mib=cap,policy=policy,**row),sort_keys=True))

if __name__=='__main__':
    main()
