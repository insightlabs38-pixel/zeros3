#!/usr/bin/env python3
"""Bounded pack-lifetime placement model over native ZeroS3 record receipts."""
from collections import Counter, defaultdict, deque
import itertools
import json
import sys

K = 1024

def schedule(data, name):
    lines = defaultdict(list)
    for row in data:
        lines[row["family"]].append(row)
    for rows in lines.values():
        rows.sort(key=lambda r: tuple(map(int,r["release"].split("-")[1].removesuffix(".tar.gz").split("."))))
    assert len(lines)==2 and all(len(rows)==4 for rows in lines.values())
    runs = [lines[k] for k in sorted(lines)]
    if name=="serial":
        return list(itertools.chain.from_iterable(runs))
    return [x for row in zip(*runs) for x in row]

def prepare(stream, keep):
    roots = defaultdict(deque)
    seen = Counter()
    steps = []
    for event in stream:
        order = list(dict.fromkeys(r["id"] for r in event["records"]))
        live = roots[event["family"]]
        live.append(order)
        if len(live)>keep:
            live.popleft()
        seen.update(order)
        owners=defaultdict(set)
        for key,versions in roots.items():
            for vers in versions:
                for record in vers:owners[record].add(key)
        steps.append((order,{k:next(iter(v)) if len(v)==1 else "shared" for k,v in owners.items()},
                      seen.copy(),[r for rr in roots.values() for r in rr]))
    return steps

def simulate(steps, weight, fixed, target, dead_pct, policy):
    # One immutable copy per digest. New data are always written in file
    # order; policies distinguish only the live carry at collection.
    packs=[]
    ingest=rewrite=peak=clean=0
    by_time=[]
    def size(p):return fixed+sum(weight[k] for k in p)
    def pack(items):
        out=[]; cur=[]; n=fixed
        for k in items:
            assert fixed+weight[k]<=target
            if cur and n+weight[k]>target:
                out.append(cur);cur=[];n=fixed
            cur.append(k);n+=weight[k]
        if cur:out.append(cur)
        return out
    for tick,(incoming,owner,seen,roots) in enumerate(steps):
        live=set(owner)
        disk={k for p in packs for k in p}
        fresh=pack(k for k in incoming if k not in disk)
        packs+=fresh; ingest+=sum(map(size,fresh))
        before=sum(map(size,packs)); peak=max(peak,before)
        keep=[]; carry=defaultdict(list)
        for p in packs:
            dead=sum(weight[k] for k in p if k not in live)
            if 100*dead < dead_pct*sum(weight[k] for k in p):
                keep.append(p);continue
            clean+=1
            for k in p:
                if k not in live:continue
                if policy=="order":bucket=0
                elif policy=="family":bucket=owner[k]
                elif policy=="seen":bucket=int(seen[k]>=2)
                elif policy=="oracle":
                    d=next((j-tick for j in range(tick+1,len(steps)) if k not in steps[j][1]),99)
                    bucket=int(d>2)
                else:raise ValueError(policy)
                carry[bucket].append(k)
        output=[p for bucket in sorted(carry) for p in pack(carry[bucket])]
        copied=sum(map(size,output)); rewrite+=copied
        peak=max(peak,before+copied) # old and new coexist until replacement
        packs=keep+output
        ids={k:i for i,p in enumerate(packs) for k in p}
        assert len(ids)==sum(map(len,packs)) and live<=set(ids)
        assert all(size(p)<=target for p in packs)
        visits=sum(len({ids[k]for k in s})for s in roots)
        by_time.append(dict(packs=len(packs),allocated=sum(map(size,packs)),
                      live_B=sum(weight[k]for k in live), root_packs=visits,roots=len(roots)))
    return dict(ingest_B=ingest,rewrite_B=rewrite,published_write_B=ingest+rewrite,peak_B=peak,
                cleaned_packs=clean, last=by_time[-1], root_packs=sum(r["root_packs"]for r in by_time),
                roots=sum(r["roots"]for r in by_time), trace=by_time)

def main(path):
    with open(path)as f: data=list(map(json.loads,f))
    assert len(data)==8
    fixed={r["fixed"]for r in data}.pop()
    per={r["perrecord"]for r in data}.pop()
    weight={}
    for r in data:
        assert sum(x["plain"]for x in r["records"])==r["plain"]
        assert r["fixed"]==fixed and r["perrecord"]==per
        for x in r["records"]:
            assert weight.setdefault(x["id"],x["stored"]+per)==x["stored"]+per
    for order in ("interleaved","serial"):
        seq=schedule(data,order)
        for retain in (1,2,3):
            steps=prepare(seq,retain)
            for cap,dead,policy in itertools.product((512*K,2<<20,8<<20),(25,50,75),("order","family","seen","oracle")):
                out=simulate(steps,weight,fixed,cap,dead,policy)
                print(json.dumps(dict(order=order,retain=retain,target_B=cap,dead_pct=dead,policy=policy,**out),sort_keys=True))

if __name__=="__main__":
    main(sys.argv[1])
