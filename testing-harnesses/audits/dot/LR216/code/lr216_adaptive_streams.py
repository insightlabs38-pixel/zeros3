#!/usr/bin/env python3
"""Read-only retention-aware placement replay; inspired by MINOS, not its SSD simulator."""
from __future__ import annotations

import argparse
from collections import defaultdict, deque
from dataclasses import dataclass, field
import heapq
import itertools

from lr212_causal_group_placement import acquire

BOUND = (2, 4, 8, 16, 32, 64, 128)
UNKNOWN = len(BOUND) + 1

def bucket(value):
    return next((k for k, hi in enumerate(BOUND) if value <= hi), len(BOUND))

def partition(hist, streams):
    """Find the best contiguous grouping for the explicitly defined pilot loss."""
    # Price the observed survival distribution, not the last prediction.
    # Weighted 90th percentile age plus explicit penalty for going beyond it.
    def loss(lo, hi):
        agg = defaultdict(int)
        for v in range(lo, hi):
            for life, size in hist[v].items():
                agg[life] += size
        total = sum(agg.values())
        if total < 1:
            return 0
        seen = 0
        for q, size in sorted(agg.items()):
            seen += size
            if seen * 10 >= total * 9:
                break
        return sum(size * (q-life if life <= q else 4*(life-q))
                   for life, size in agg.items())

    # The number of virtual labels is only eight. Evaluate every adjacent
    # split exactly so the grouping has no coordinate-descent starting bias.
    pick = min((sum(loss(lo, hi) for lo, hi in zip((0,*cuts), (*cuts,UNKNOWN))),
                cuts)
               for cuts in itertools.combinations(range(1, UNKNOWN), streams-1))[1]
    return pick

@dataclass
class Rec:
    charge: int
    born: int
    predicted: int
    dead: bool = False

@dataclass
class Seg:
    records: list = field(default_factory=list)
    used: int = 0
    def put(self, r):
        self.records.append(r)
        self.used += r.charge

def run(events, cap, lag, mode, streams, close_at_collect):
    sealed, opened, roots = [], {}, {}
    due, serial = [], 0
    hist = [defaultdict(int) for _ in range(UNKNOWN)]
    gaps = defaultdict(lambda: deque(maxlen=3))
    last = {}
    user = carry = freed = high = victims = unfilled = expiry_n = 0
    cuts = (2,5)
    changes = 0
    epochs = defaultdict(list)
    for e, path, n in events:
        epochs[e].append((path,n))

    def accept(r, stream):
        group = opened.get(stream)
        if group is None or group.used + r.charge > cap:
            if group is not None:
                sealed.append(group)
            group = opened[stream] = Seg()
        group.put(r)

    def expiry(t):
        nonlocal expiry_n
        while due and due[0][0] <= t:
            age, _, r = heapq.heappop(due)
            assert not r.dead
            r.dead = True
            expiry_n += 1
            if r.predicted < UNKNOWN:
                hist[r.predicted][age-r.born] += r.charge

    def collect():
        nonlocal carry, freed, victims, sealed, unfilled
        if close_at_collect:
            for g in opened.values():
                unfilled += cap-g.used
                sealed.append(g)
            opened.clear()
        remain, survive = [], []
        for g in sealed:
            live = [r for r in g.records if not r.dead]
            one_live = sum(r.charge for r in live)
            if one_live * 10 > g.used * 7:
                remain.append(g)
            else:
                survive.extend(live)
                carry += one_live
                freed += g.used-one_live
                victims += 1
        sealed = remain
        for r in survive:
            accept(r, -1)

    first, last_epoch = min(epochs), max(epochs)
    for t in range(first, last_epoch+1):
        expiry(t)
        if (t-first)%16 == 0 and t != first:
            collect()
            if mode == "adaptive" and sum(len(x) for x in hist) >= 4:
                p = partition(hist,streams)
                changes += p != cuts
                cuts = p
        for path,n in epochs[t]:
            old = roots.pop(path,None)
            if old is not None:
                serial += 1
                heapq.heappush(due,(t+lag,serial,old))
            if path in last:
                gaps[path].append(t-last[path])
            last[path] = t
            if n is None:
                continue
            if mode == "avg-gap":
                pred = (sum(gaps[path]) // len(gaps[path]))+lag if gaps[path] else -1
            else:
                pred = gaps[path][-1]+lag if gaps[path] else -1
            r = Rec(min(n,cap),t,bucket(pred) if pred >= 0 else UNKNOWN)
            if mode == "single":
                stream = 0
            elif mode == "adaptive" and changes:
                stream = sum(r.predicted >= k for k in cuts)
            else:
                stream = sum(r.predicted>=k for k in (2,5))
                stream = min(stream,streams-1)
            if mode != "single" and r.predicted == UNKNOWN:
                stream = streams-1
            roots[path] = r
            accept(r,stream)
            user += r.charge
        expiry(t)
        high = max(high,sum(g.used for g in sealed)+sum(g.used for g in opened.values()))
    collect()
    remaining = sum(g.used for g in sealed)+sum(g.used for g in opened.values())
    pinned = sum(r.charge for r in roots.values())+sum(r.charge for _,_,r in due)
    assert pinned <= remaining
    assert remaining + freed == user
    return user,carry,freed,remaining,high,victims,sum(g.used for g in opened.values()),unfilled,pinned,expiry_n,changes

def main():
    p=argparse.ArgumentParser()
    p.add_argument("repo");p.add_argument("pin")
    args=p.parse_args()
    print("scope\tcharge\twindow\tevents\tcap_B\tretention\tforce_close\tmode\tstreams\tuser_B\tcarry_B\tfreed_B\tremaining_B\tpeak_B\tvictims\topen_B\tfrontier_slack_B\tlogical_live_B\texpiries\treplans")
    for core,shape in itertools.product((False,True),("flat","shape")):
        end,events=acquire(args.repo,args.pin,core,shape)
        split=end//2
        for w,ev in (("older",[r for r in events if r[0]<=split]),("heldout",[r for r in events if r[0]>split])):
            for cap,lag,force in itertools.product((4<<10,16<<10,64<<10),(0,8,32),(False,True)):
                for m,k in (("single",1),("last-gap",3),("avg-gap",3),("adaptive",2),("adaptive",3),("adaptive",4)):
                    print("root-go" if core else "all",shape,w,len(ev),cap,lag,int(force),m,k,
                          *run(ev,cap,lag,m,k,force),sep="\t")

if __name__=="__main__":
    main()
