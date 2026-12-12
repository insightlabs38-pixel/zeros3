#!/usr/bin/env python3
"""Equal-physical-budget cache model using LR649 pack extents.

No filesystem, content, or shadow IO: it prices the logical data block union.
"""
from collections import OrderedDict,defaultdict
import re
import sys

BLOCK, PAGE, TAG = 4096, 16384, 8
def blocks(lo, n):
    return range(lo//BLOCK,(lo+n-1)//BLOCK+1)

def charge(idx,layout):
    if layout=="stride":
        return set(blocks(idx*(PAGE+TAG),PAGE+TAG))
    # Prefix and data bitplanes are nonoverlapping, so an abstract pair of
    # identifiers describes ext4 block union without predicting file length.
    return {(0,i) for i in blocks(idx*PAGE,PAGE)}|{(1,i) for i in blocks(idx*TAG,TAG)}

def outcome(touches,budget,layout):
    objects=OrderedDict()
    used=hits=admitted=skipped=evicted=0
    for obj,idx in touches:
        if obj in objects:
            pages,alloc=objects[obj]
            objects.move_to_end(obj)
            if idx in pages:
                hits+=1
                continue
        else:
            pages,alloc=set(),set()
        new=charge(idx,layout)-alloc
        needed=len(new)*BLOCK
        # Can't reclaim a file currently being written: same object granularity
        # and keep rule for both layouts.
        if needed+len(alloc)*BLOCK>budget:
            skipped+=1
            continue
        while needed+used>budget:
            victim=next((k for k in objects if k!=obj),None)
            if victim is None:break
            _,a=objects.pop(victim)
            used-=len(a)*BLOCK
            evicted+=1
        if needed+used>budget:
            skipped+=1
            continue
        alloc.update(new);pages.add(idx)
        used+=needed
        objects[obj]=(pages,alloc)
        admitted+=1
    assert hits+admitted+skipped==len(touches) and used<=budget
    return hits,admitted,skipped,evicted,used

assert len(charge(19,"stride"))==5
assert len(charge(19,"aligned-prefix"))==5
assert len(charge(19,"aligned-prefix")|charge(30,"aligned-prefix"))==9
assert len(charge(19,"stride")|charge(30,"stride"))==10
if sys.argv[1:]==["--self-test"]:
    print("sparse control passes")
    raise SystemExit
family=defaultdict(list)
for line in open(sys.argv[1]):
    m=re.search(r"LR649 span family=(\w+) object=(\d+) bundle=\w+ lo=(\d+) hi=(\d+)",line)
    if m:
        f,obj,start,end=m.groups()
        family[f].append((int(obj),int(start)//PAGE,int(end)//PAGE))
assert set(family)=={"curl","zstd"}
def age_workloads(name,rows):
    rows=sorted(rows)
    mids=[(o,(a+b)//2) for o,a,b in rows]
    # "Same keys repeatedly": scale independent simultaneous tenant generations
    # by making independent copies of the authentic archive layout.
    dense=[(o,p) for o,a,b in rows for p in range(a,b+1)]
    hot=[]
    for g in range(4):
        hot.extend(((g,o),p) for o,p in mids)
    scans=[]
    for e in range(6):
        scans.extend(hot)
        scans.extend(((10+e,o),p) for o,p in dense[::31])
        scans.extend(hot)
    return {name+"-hot":hot*5,name+"-scan-interference":scans}
workloads={}
for k,v in family.items():workloads.update(age_workloads(k,v))
workloads["tiny-object-control"]=[(j,0) for j in range(96)]*4
workloads["dense-control"]=[(0,j) for j in range(128)]*4
print("workload,cap_kib,layout,touches,hits,admits,skips,object_evictions,charged_last")
for name,trace in workloads.items():
    for cap in (512,1024,1536,2048,4096):
        for mode in ("stride","aligned-prefix"):
            result=outcome(trace,cap<<10,mode)
            print(",".join(map(str,(name,cap,mode,len(trace),*result))))
