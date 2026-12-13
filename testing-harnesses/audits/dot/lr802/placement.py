#!/usr/bin/env python3
"""Bounded-pack placement probe on exact archived CDC identities and lengths."""
import argparse
import csv
import hashlib
from collections import Counter, defaultdict
from dataclasses import dataclass
from pathlib import Path
import struct
import sys

MIB = 1 << 20


@dataclass
class Pack:
    id: int
    records: list
    size: int = 0


def read_history(paths):
    by_digest, sizes, versions = {}, [], []
    for path in paths:
        data = path.read_bytes()
        assert data and len(data) % 36 == 0, path
        refs = []
        for digest, n in struct.iter_unpack("<32sI", data):
            k = by_digest.setdefault(digest, len(sizes))
            if k == len(sizes):
                sizes.append(n)
            assert n > 0 and sizes[k] == n, path
            refs.append(k)
        versions.append(refs)
    return sizes, versions


def experiment(sizes, arrivals, target, cap, head_cap, placement, streams, overhead=0, capture=None, choose=None):
    resident, active, rec_age, rec_class = {}, {}, {}, {}
    uses, packs, heads = Counter(), {}, {}
    lifetime = defaultdict(list)
    route = {}
    high_novelty_seen = False
    next_id = tick = 0
    head_seen = {}
    footprint = peak = initial = rewritten = reclaimed = 0
    open_peak = 0
    expiry = defaultdict(list)
    last = {}
    # Last-reference dates are an offline comparator only. Zero chance
    # of looking at them on an online branch is a deliberate invariant.
    if placement == "oracle":
        for t, role, duration, refs in arrivals:
            for k in refs:
                last[k] = max(last.get(k, 0), t + duration)

    def bucket(t, k, role):
        if streams==1:
            return 0
        if placement=="fixed":
            return min(streams-1, role)
        if placement in ("unique","evidence"):
            return min(streams-1,route.get(k,0))
        if placement=="oracle":
            rem = max(0,last[k]-t)
        else:
            seen = lifetime[role][-96:]
            center = sorted(seen)[len(seen)//2] if seen else [2,4,9][role]
            rem = max(1, center - (t-rec_age[k])) if k in rec_age else center
        return min(streams-1, max(0, (rem-1).bit_length()-1))

    def append(k, lane):
        nonlocal next_id, tick, footprint, peak, open_peak
        n = sizes[k]
        p = heads.get(lane)
        if p is None or p.size+n>target:
            p=Pack(next_id,[],overhead)
            footprint+=overhead
            next_id+=1
            heads[lane]=p
            packs[p.id]=p
        p.records.append(k)
        p.size+=n
        resident[k]=p.id
        footprint+=n
        peak=max(peak,footprint)
        tick+=1
        head_seen[lane]=tick
        # An equal, optional global open-byte budget. Seal the oldest
        # physical head rather than charging extra capacity to the baseline.
        while sum(p.size for p in heads.values())>head_cap:
            del heads[min(heads,key=lambda x:(head_seen[x],x))]
        open_peak=max(open_peak,sum(p.size for p in heads.values()))

    def check():
        physical={k:i for i,p in packs.items() for k in p.records}
        assert len(physical)==sum(len(p.records) for p in packs.values())
        assert physical==resident
        assert sum(p.size for p in packs.values())==footprint==initial-reclaimed+next_id*overhead
        assert all(k in resident for k in uses)
        assert all(v>0 for v in uses.values())
        assert all(p.size==overhead+sum(sizes[k] for k in p.records) for p in packs.values())

    by_time=defaultdict(list)
    for t,r,du,refs in arrivals:
        by_time[t].append((r,du,refs))
    for t in range(max(by_time)+1):
        for role,duration,refs in by_time[t]:
            ident=(t,len(active),role)
            assert ident not in active
            refs=set(refs)
            active[ident]=refs
            expiry[t+duration].append(ident)
            for k in sorted(refs):
                if k not in uses:
                    rec_age[k]=t
                    rec_class[k]=role
                uses[k]+=1
                rec_class[k]=max(rec_class[k],role)
            # Sets only govern liveness; placement follows real stream order.
        for role,duration,refs in by_time[t]:
            admit=False
            if placement in ("unique","evidence"):
                cur=set(refs)
                available=sum(sizes[k] for k in cur if k not in resident)
                total=sum(sizes[k] for k in cur)
                novel=available*4>=3*total
                admit=bool(role) and novel and (placement=="unique" or high_novelty_seen)
                high_novelty_seen=high_novelty_seen or novel
            for k in refs:
                if k not in resident:
                    if placement in ("unique","evidence"):
                        route[k]=role if admit else 0
                    initial+=sizes[k]
                    append(k,bucket(t,k,role))
        for root in expiry[t]:
            for k in active.pop(root):
                uses[k]-=1
                if uses[k]==0:
                    lifetime[rec_class[k]].append(max(1,t-rec_age[k]))
                    del uses[k]
        eligible=[]
        open_ids={p.id for p in heads.values()}
        for i,p in packs.items():
            live=sum(sizes[k] for k in p.records if k in uses)
            if live==0 or i not in open_ids and 2*live<=p.size:
                eligible.append((live,p.size,i))
        # Preserve practical byte limit. Prefer wholly dead, then lower
        # live ratio, with byte and stable ID tie-breaks.
        eligible.sort(key=lambda x:(x[0]/x[1],-x[1],x[2]))
        if choose is not None:
            selected=choose(tuple(eligible),cap)
            eligible=[x for x in eligible if x[2] in selected]
        copied=0
        for live,size,i in eligible:
            if copied+live>cap:
                continue
            p=packs.pop(i)
            for lane,h in list(heads.items()):
                if h.id==i:
                    del heads[lane]
            for k in p.records:
                assert resident.pop(k)==i
                if k in uses:
                    append(k,bucket(t,k,rec_class[k]))
            copied+=live
            rewritten+=live
            reclaimed+=size-live
            footprint-=size
        check()
    root_packs=0
    for refs in active.values():
        root_packs+=len({resident[k] for k in refs})
    live=sum(sizes[k] for k in uses)
    if capture is not None:
        capture["packs"]=[packs[i].records for i in sorted(packs)]
        capture["versions"]=[r[0] for r in sorted(active)]
    return (initial,rewritten,reclaimed,footprint,live,peak,open_peak,root_packs,len(packs))


def scenarios(versions):
    count=len(versions)
    yield "ordinary",[(i,0,2,r) for i,r in enumerate(versions)]
    yield "pinned",[(i,2 if i%4==0 else 0,10 if i%4==0 else 2,r)
                    for i,r in enumerate(versions)]
    # Deliberate overlap, not natural archives: identical pinned copies of
    # some generations under distinct logical roots.
    rows=[(i,0,2,r) for i,r in enumerate(versions)]
    rows.extend((i+1,2,10,versions[i]) for i in range(count-1) if i%2==0)
    yield "pinned-alias-control",sorted(rows,key=lambda r:(r[0],r[1]))


def main():
    p=argparse.ArgumentParser()
    p.add_argument("--labels",required=True)
    p.add_argument("--pack-overhead",type=int,default=0)
    p.add_argument("refs",type=Path,nargs="+")
    args=p.parse_args()
    sizes,v=read_history(args.refs)
    print("# pinned CDC refs",hashlib.sha256(b"".join(x.read_bytes() for x in args.refs)).hexdigest(), file=sys.stderr)
    out=csv.writer(sys.stdout,lineterminator="\n")
    out.writerow("trace scenario target rewrite_cap head_cap policy streams initial rewritten reclaimed final live peak open_peak roots_packs packs".split())
    for scenario,arr in scenarios(v):
        for target in (MIB,4*MIB,8*MIB):
            for cap in (target,4*target):
                for head_cap in (target,3*target):
                    for mode,lanes in [("fifo",1),("fixed",2),("fixed",3),("online",2),("online",3),("oracle",2),("oracle",3)]:
                        row=experiment(sizes,arr,target,cap,head_cap,mode,lanes,args.pack_overhead)
                        out.writerow((args.labels,scenario,target,cap,head_cap,mode,lanes,*row))


if __name__=="__main__":
    main()
