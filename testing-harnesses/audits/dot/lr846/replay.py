#!/usr/bin/env python3
"""Generation-scoped proofs of empty ranges: synthetic work counting only."""
from bisect import bisect_left
from collections import OrderedDict
import json
import random

N = 24_576
MIN = 16
CAP = 32

class Proofs:
    def __init__(self, invalidate_all):
        self.p = OrderedDict()
        self.invalidate_all = invalidate_all
        self.proof_hops = self.rows = self.ready = self.invalidated = 0

    def invalidate(self, key=None):
        for start, end in list(self.p):
            if key is None or self.invalidate_all or start <= key < end:
                del self.p[start, end]
                self.invalidated += 1

    def scan(self, keys, live, lo, hi):
        proofs = sorted(self.p)
        starts = [a for a, _ in proofs]
        i, stop = bisect_left(keys, lo), bisect_left(keys, hi)
        dead_start, run, out = None, 0, []

        def remember(first, limit, n):
            if n < MIN:
                return
            proof = (first, limit)
            if proof not in self.p:
                self.ready += 1
            self.p[proof] = None
            self.p.move_to_end(proof)
            if len(self.p) > CAP:
                self.p.popitem(last=False)

        while i < stop:
            k = keys[i]
            p = bisect_left(starts, k + 1) - 1
            if p >= 0 and k < proofs[p][1]:
                # The prior scan proved the whole half-open range after merge.
                # Reacquire each snapshot's current ordered key list; don't store positions.
                self.proof_hops += 1
                i = bisect_left(keys, min(hi, proofs[p][1]), i, stop)
                if proofs[p] in self.p:
                    self.p.move_to_end(proofs[p])
                dead_start, run = None, 0
                continue
            self.rows += 1
            if k in live:
                remember(dead_start, k, run)
                out.append(k)
                dead_start, run = None, 0
            else:
                if run == 0:
                    dead_start = k
                run += 1
            i += 1
        remember(dead_start, hi, run)
        return out

def lane(shape, updates):
    rng = random.Random(846)
    base = set(range(0, 2*N, 2))
    if shape == "cluster":
        deletes = {k for k in base if any(a <= k < a+512 for a in range(1024,2*N,2048))}
    else:
        deletes = set(rng.sample(sorted(base),N//4))
    older_overlay = {k:False for k in deletes}
    # These are legitimate interior insertions, invisible to a single-list proof.
    for k in range(1101,1800,101):
        older_overlay[k] = True
    newer_overlay = {}
    arms = [Proofs(True), Proofs(False)]
    first, assertions = 0, 0
    unsafe_counterexample = any(k not in base and v and
        any(a <= k < a+512 for a in range(1024,2*N,2048)) for k,v in older_overlay.items())
    for epoch in range(48):
        if updates == "reopen" and epoch in (12,24,36):
            for p in arms:
                p.invalidate()
        elif updates in ("outside","mixed") and epoch > 0:
            k = 2*N+2*epoch if updates=="outside" or epoch%2 else 1125+epoch
            v = epoch%3 != 0
            newer_overlay[k] = v
            for p in arms:
                p.invalidate(k)
        live = (base|{k for k,v in older_overlay.items() if v})-{k for k,v in older_overlay.items() if not v}
        live = (live|{k for k,v in newer_overlay.items() if v})-{k for k,v in newer_overlay.items() if not v}
        keys = sorted(base|older_overlay.keys()|newer_overlay.keys())
        queries = [(960+i*2048,1380+i*2048) for i in range(6)]
        queries += [(1020,1720),(0,511),(1024+epoch%5,1301+epoch%11),(2*N,2*N+100)]
        for lo,hi in queries:
            piece=keys[bisect_left(keys,lo):bisect_left(keys,hi)]
            first+=len(piece)
            want=[k for k in piece if k in live]
            for arm in arms:
                assert arm.scan(keys,live,lo,hi)==want,(shape,updates,epoch,lo,hi)
                assert len(arm.p) <= CAP
                assertions += 1
    return {"shape":shape,"churn":updates,"stock_rows":first,"exact_scans":assertions,
            "naive_overlay_is_unsafe":unsafe_counterexample,
            "arms":[{"mode":"invalidate-all" if a.invalidate_all else "intersecting",
                     "rows":a.rows,"proof_hops":a.proof_hops,"created":a.ready,"invalidations":a.invalidated}
                     for a in arms]}

if __name__=="__main__":
    lanes=[lane(sh,u) for sh in ("cluster","spread") for u in ("stable","outside","mixed","reopen")]
    assert sum(r["exact_scans"] for r in lanes)==7680
    assert all(x["naive_overlay_is_unsafe"] for x in lanes if x["shape"]=="cluster")
    print(json.dumps({"schema":1,"max_proofs":CAP,"min_deleted_run":MIN,"lanes":lanes},indent=2))
