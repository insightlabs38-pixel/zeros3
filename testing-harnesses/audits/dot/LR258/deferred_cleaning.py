#!/usr/bin/env python3
"""Bounded online delayed collection with terminal identical liveness."""
from collections import Counter
import itertools
import json
import sys

from lifetime_placement import prepare, schedule, simulate

POLICIES = ("immediate","two","three","slack10","slack25")

def replay(steps, weight, fixed, target, dead_pct, policy):
    def payload(pack):
        return sum(weight[k] for k in pack)
    def size(pack):
        return fixed+payload(pack)
    def pack(keys):
        output, pending, n = [], [], fixed
        for k in keys:
            assert fixed+weight[k]<=target
            if pending and n+weight[k]>target:
                output.append(pending)
                pending, n = [], fixed
            pending.append(k)
            n+=weight[k]
        if pending:
            output.append(pending)
        return output
    def collect(packs, live, threshold):
        remaining, carry = [], []
        selected = 0
        for block in packs:
            dead = sum(weight[k] for k in block if k not in live)
            if dead == 0 or 100*dead < threshold*payload(block):
                remaining.append(block)
            else:
                selected += 1
                carry.extend(k for k in block if k in live)
        written=pack(carry)
        return remaining+written, sum(map(size,written)), selected
    current=[]
    ingest=rewrite=peak=visits=cleaned=0
    inactive_area=inactive_max=0
    collections=0
    for tick,(incoming,owners,_,roots) in enumerate(steps,1):
        live=set(owners)
        already={k for p in current for k in p}
        fresh=pack(k for k in incoming if k not in already)
        current+=fresh
        ingest+=sum(map(size,fresh))
        prev=sum(map(size,current))
        live_bytes=sum(weight[k] for k in live)
        dead=sum(weight[k] for p in current for k in p if k not in live)
        start=(policy=="immediate" or tick%2==0 and policy=="two" or
               tick%3==0 and policy=="three" or
               policy=="slack10" and 100*dead>10*live_bytes or
               policy=="slack25" and 100*dead>25*live_bytes)
        cost=0
        if start:
            current,cost,c=collect(current,live,dead_pct)
            rewrite+=cost
            cleaned+=c
            collections+=bool(c)
        peak=max(peak,prev+cost)
        loc={k:i for i,p in enumerate(current) for k in p}
        assert len(loc)==sum(map(len,current)) and set(live)<=loc.keys()
        visits+=sum(len({loc[k] for k in s}) for s in roots)
        leftover=sum(weight[k] for k in loc if k not in live)
        inactive_area+=leftover
        inactive_max=max(inactive_max,leftover)
    pre_end=sum(map(size,current))
    cleaned_current,fuel,tail_clean=collect(current,live,1)
    # Threshold 1 requires integer comparisons and could retain <1%-dead
    # packs. With identical final liveness require precisely every dead byte.
    if any(k not in live for p in cleaned_current for k in p):
        cleaned_current,fuel,tail_clean=collect(current,live,0)
    tail=sum(map(size,cleaned_current))
    loc={k:i for i,p in enumerate(cleaned_current) for k in p}
    assert set(loc)==live and len(loc)==sum(map(len,cleaned_current))
    after_visits=sum(len({loc[k] for k in s}) for s in roots)
    return dict(ingest_B=ingest,rewrite_B=rewrite,write_B_before_end=ingest+rewrite,
                write_B=ingest+rewrite+fuel,terminal_rewrite_B=fuel,final_B=tail,
                before_terminal_B=pre_end,peak_B=max(peak,pre_end+fuel),
                peak_B_before_end=peak,root_packs=visits,terminal_root_packs=after_visits,
                expiry_residue_B_ticks=inactive_area,expiry_residue_max_B=inactive_max,
                cleaned_packs=cleaned,terminal_cleaned_packs=tail_clean,collection_ticks=collections)

def main(path):
    with open(path) as f:
        rows=[json.loads(line) for line in f]
    (fixed,)={r["fixed"] for r in rows}
    (per,)={r["perrecord"] for r in rows}
    weight={}
    for row in rows:
        for r in row["records"]:
            assert weight.setdefault(r["id"],r["stored"]+per)==r["stored"]+per
    for order,keep in itertools.product(("interleaved","serial"),(1,2,3)):
        steps=prepare(schedule(rows,order),keep)
        for target,dead in itertools.product((512<<10,2<<20,8<<20),(25,50,75)):
            for policy in POLICIES:
                result=replay(steps,weight,fixed,target,dead,policy)
                if policy=="immediate":
                    ref=simulate(steps,weight,fixed,target,dead,"order")
                    assert result["write_B_before_end"]==ref["published_write_B"]
                    assert result["peak_B_before_end"]==ref["peak_B"]
                    assert all(result[k]==ref[k] for k in ("rewrite_B","root_packs","cleaned_packs"))
                print(json.dumps(dict(order=order,retain=keep,target_B=target,dead_pct=dead,policy=policy,**result),sort_keys=True))

if __name__=="__main__":
    main(sys.argv[1])
