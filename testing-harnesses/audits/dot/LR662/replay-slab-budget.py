#!/usr/bin/env python3
"""Object-vs-slab LRU under equal physical-block budgets.

Trace members come from LR649; the schedule is constructed, not collected
from a real serving workload. Count hot and scan hits separately.
"""
from collections import defaultdict, OrderedDict
import re
import sys

BLOCK,PAGE,TAG=4096,16384,8

def blocks(lo,n):
    return range(lo//BLOCK,(lo+n-1)//BLOCK+1)

def price(idx,geometry):
    if geometry=="stride":
        return set(blocks(idx*(PAGE+TAG),PAGE+TAG))
    span=geometry*PAGE+BLOCK
    q,r=divmod(idx,geometry)
    data=q*span+r*PAGE
    tag=q*span+geometry*PAGE+r*TAG
    return set(blocks(data,PAGE))|set(blocks(tag,TAG))

def simulate(trace,cap,geometry,slabEvict,keep_hot=False):
    cache=OrderedDict()
    alloc=cold=ev=hot=skipped=0
    for kind,obj,p in trace:
        unit=(obj,p//geometry) if slabEvict else (obj,0)
        seen,bed=cache.get(unit,(set(),set()))
        if p in seen:
            if kind=="hot":hot+=1
            else:cold+=1
            cache.move_to_end(unit)
            continue
        novel=price(p,geometry)-bed
        charge=BLOCK*len(novel)
        if charge+BLOCK*len(bed)>cap or (keep_hot and kind=="scan" and alloc+charge>cap):
            skipped+=1
            continue
        while alloc+charge>cap:
            victim=next((x for x in cache if x!=unit),None)
            if victim is None:break
            _,old=cache.pop(victim)
            alloc-=BLOCK*len(old)
            ev+=1
        if charge+alloc>cap:
            skipped+=1
            continue
        seen.add(p);bed.update(novel)
        alloc+=charge
        cache[unit]=(seen,bed)
        cache.move_to_end(unit)
    assert alloc<=cap
    return hot,cold,ev,skipped,alloc

def build_traces(fname):
    by=defaultdict(list)
    for l in open(fname):
        m=re.search(r"LR649 span family=(\w+) object=(\d+) bundle=\w+ lo=(\d+) hi=(\d+)",l)
        if m:
            lane,ob,lo,hi=m.groups()
            by[lane].append((int(ob),int(lo)//PAGE,int(hi)//PAGE))
    assert set(by)=={"curl","zstd"}
    for lane,rows in by.items():
        rows=sorted(rows)
        mids=[(o,(a+b)//2) for o,a,b in rows]
        # Four hot epochs preserve only the first midpoints on a bundle;
        # scans comprise real other member offsets and intervals.
        hot=[(o,p) for o,p in mids if p<96]
        cold=[(o,p) for o,a,b in rows for p in range(a,b+1,5) if p>=96]
        for pattern in ("locality-with-scans","uniform-hot"):
            trace=[]
            for rep in range(8):
                selected=hot if pattern=="locality-with-scans" else mids
                trace.extend(("hot",(ob,g),p) for g in range(3) for ob,p in selected)
                if pattern=="locality-with-scans":
                    trace.extend(("scan",(ob,rep%3),p) for ob,p in cold)
                trace.extend(("hot",(ob,g),p) for g in range(3) for ob,p in selected)
            yield lane+"-"+pattern,trace

assert len(price(0,512)|price(30,512))==9
assert len(price(0,"stride")|price(30,"stride"))==10
if sys.argv[1:]==["--self-test"]:
    print("budget and geometry controls passed")
    raise SystemExit
print("trace,cap_kib,layout,eviction_unit,admission,hot_touches,scan_touches,hot_hits,scan_hits,evictions,skips,final_blocks_bytes")
for label,trace in build_traces(sys.argv[1]):
    for cap in (512,1024,1536,2048):
        for geom,slab in [("stride",False),(512,False),(64,False),(64,True),(128,True),(256,True),(512,True)]:
            for guarded in (False,True):
                if guarded and "scan" not in label:continue
                r=simulate(trace,cap<<10,geom,slab,guarded)
                unit="slab" if slab else "object"
                admission="scan-slack-only" if guarded else "ordinary"
                print(",".join(map(str,(label,cap,geom,unit,admission,sum(k=="hot" for k,_,_ in trace),sum(k=="scan" for k,_,_ in trace),*r))))
