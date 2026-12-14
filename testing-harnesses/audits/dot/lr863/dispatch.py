#!/usr/bin/env python3
"""Offline completion-order sensitivity, not a new admission/budget policy."""
import heapq
import json
import random
import statistics
from collections import Counter, defaultdict


def run(sizes, durations, count, order):
    assert sorted(order) == list(range(len(sizes)))
    slots = [(0.0, w) for w in range(count)]
    heapq.heapify(slots)
    finished = []
    first_small = []
    rank = statistics.median(sizes)
    for i in order:
        start, worker = heapq.heappop(slots)
        when = start + durations[i]
        heapq.heappush(slots, (when, worker))
        finished.append((i, when))
        if sizes[i] <= rank:
            first_small.append(when)
    assert sorted(i for i, _ in finished) == list(range(len(sizes)))
    small = sorted(first_small)
    return (max(t for _, t in finished), small[(len(small) - 1)//2])


def order_for(cost, horizon):
    n = len(cost)
    if horizon == 0:
        return list(range(n))
    if horizon == n:
        return sorted(range(n), key=lambda i: (-cost[i], i))
    out = []
    for i in range(0, n, horizon):
        out.extend(sorted(range(i,min(n, i+horizon)),key=lambda j:(-cost[j],j)))
    return out


def cases():
    for seed in range(48):
        rng = random.Random(863_000 + seed)
        n=24+(seed%4)*24
        lean=[1.0 + 0.03*rng.randrange(11) for _ in range(n)]
        uneven=[0.26 + rng.randrange(20)*0.10 for _ in range(n)]
        uneven[-1]=10.0
        uneven[-3]=13.0
        spread=uneven[:]
        rng.shuffle(spread)
        reversed_cost=[0.6+3.0/(s+0.1) for s in spread]
        drift=spread[:]
        for i in rng.sample(range(n), 4):
            drift[i]+=rng.randrange(5,21)
        skew = [max(0.1, s*(0.25 if i%4==0 else 1.7)) for i,s in enumerate(spread)]
        yield "equal", lean, [0.12+s for s in lean]
        yield "large_tail", uneven, [0.12+s for s in uneven]
        yield "spread", spread, [0.12+s for s in spread]
        yield "decode_inversion", spread, reversed_cost
        yield "latent_slow", spread, drift
        yield "tier_mix", spread, skew


def summarize(xs):
    return {
        "n": len(xs),
        "median": round(statistics.median(xs), 4),
        "p90": round(sorted(xs)[int(.90*(len(xs)-1))], 4),
        "worst": round(max(xs), 4),
        "wins_over_3pct": sum(x < .97 for x in xs),
        "regressions_over_3pct": sum(x > 1.03 for x in xs),
    }


results = defaultdict(lambda:[[],[]])
cases_hit=Counter()
for label,sizes,duration in cases():
    for w in (2,4,8):
        # Current scrub's inventory-prefix assignment is held fixed.
        baseline = run(sizes,duration,w,range(len(sizes)))
        assert baseline==run(sizes,duration,w,order_for(sizes,0))
        for name,k in (("window_2w",2*w),("global",len(sizes))):
            order=order_for(sizes,k)
            got = run(sizes,duration,w,order)
            assert sum(sizes[i] for i in sorted(order)) == sum(sizes)
            for column,(a,b) in enumerate(zip(got, baseline)):
                results[(label,w,name)][column].append(a/b)
            cases_hit[name]+=1
print(json.dumps({"interpretation":"synthetic parallel-service model, exact equal coverage, ratios vs FIFO",
                  "cases":dict(cases_hit),
                  "results":[dict(fixture=l,workers=w,policy=p,makespan=summarize(t),small_median=summarize(s))
                                           for (l,w,p),(t,s) in sorted(results.items())]},indent=2))
