"""Replay completed build events under hypothetical shared table budgets.

Instrumented build order is completion order, not an exact concurrent LRU
access trace. Retained cost includes original decoded source capacity as a
conservative upper bound. Results estimate repeated build opportunity only;
they do not predict CPU or wall-time savings or authorize cached source reuse.
"""
import argparse
import collections
import re

parser = argparse.ArgumentParser()
parser.add_argument("trace")
args = parser.parse_args()
rows = []
phase = 0
for line in open(args.trace):
    if line.startswith("BACKLOG_INDEX"):
        m = re.search(r"sha=(\w+) params=(\{.*?\}) cost=(\d+) source=(\d+) load_ns=(\d+) build_ns=(\d+)", line)
        if m is None:
            raise ValueError(line)
        rows.append(((m[1], m[2]), int(m[3]), int(m[6]), phase))
    elif "phase=slice-" in line:
        phase += 1
print("builds", len(rows), "distinct", len({r[0] for r in rows}), "slices", phase)
for mib in (8, 16, 24, 32, 48, 64, 96):
    cache = collections.OrderedDict()
    used = hits = cross = 0
    for key, cost, duration, phase in rows:
        if key in cache:
            oldcost, oldphase = cache.pop(key)
            cache[key] = (cost, phase)
            hits += 1
            cross += oldphase != phase
        elif cost <= mib << 20:
            while used + cost > mib << 20:
                _, (oldcost, _) = cache.popitem(last=False)
                used -= oldcost
            cache[key] = (cost, phase)
            used += cost
    print("budget_mib", mib, "repeated", hits, "cross_slice", cross, "retained", used)

# Offline future-aware upper control at variable cost. Skip admissions with
# no future use; evict farthest next completion order. This is not claimed
# optimal for variable-size objects, nor implementable as online policy.
future = collections.defaultdict(collections.deque)
for i,(key,_,_,_) in enumerate(rows):
    future[key].append(i)
for mib in (8,16,24,32,48,64,96):
    future = collections.defaultdict(collections.deque)
    for i,(key,_,_,_) in enumerate(rows):
        future[key].append(i)
    cache = {}
    used = hits = cross = 0
    for i,(key,cost,_,phase) in enumerate(rows):
        future[key].popleft()
        if key in cache:
            oldcost,oldphase=cache.pop(key)
            used-=oldcost
            hits+=1
            cross+=oldphase!=phase
        if future[key] and cost<=mib<<20:
            if used+cost>mib<<20:
                # Include the new candidate in the choice. If it is the
                # farthest next use, do not evict a closer one.
                candidates=[(future[k][0] if future[k] else len(rows),k) for k in cache]+[(future[key][0],key)]
                while used+cost>mib<<20:
                    _,victim=max(candidates)
                    if victim==key:break
                    candidates=[v for v in candidates if v[1]!=victim]
                    c,_=cache.pop(victim);used-=c
            if used+cost<=mib<<20:
                cache[key]=(cost,phase);used+=cost
    print("future_aware_budget_mib",mib,"repeated",hits,"cross_slice",cross,"retained",used)
