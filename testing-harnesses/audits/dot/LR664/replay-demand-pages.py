#!/usr/bin/env python3
"""Demand-only page geometry model from actual MA2047 signed read extents.

Engine-level decoder decisions and offset addressing are held fixed. No
readahead, seed, traffic scheduling, eviction races, or physical disk budget.
"""
from collections import OrderedDict, defaultdict
import re
import sys

def replay(rows,width,budget):
    cache=OrderedDict()
    used=preserved=wire=gets=hits=misses=0
    for obj,size,off,n in rows:
        assert 0<=off<size and 0<n<=size-off
        last_missing=None
        for pageidx in range(off//width,(off+n-1)//width+1):
            start=pageidx*width
            length=min(size-start,width)
            page=(obj,pageidx)
            if page in cache:
                hits+=1
                cache.move_to_end(page)
                last_missing=None
                continue
            misses+=1
            if last_missing is None or last_missing+1!=pageidx:
                gets+=1
            last_missing=pageidx
            if length<=budget:
                cache[page]=length
                used+=length
            while used>budget:
                _,evicted=cache.popitem(last=False)
                used-=evicted
            wire+=length
        preserved+=n
    assert used<=budget
    return preserved,gets,wire,hits,misses,used

assert replay([(0,32768,10,1),(0,32768,10,1)],4096,4096)==(2,1,4096,1,1,4096)
assert replay([(0,9000,8000,1000)],4096,16384)==(1000,1,4904,0,2,4904)
if sys.argv[1:]==["--self-test"]:
    print("demand page controls passed")
    raise SystemExit
rows=defaultdict(list)
actual={}
for line in open(sys.argv[1]):
    m=re.search(r"MA2047 extent family=(\w+) pattern=(\w+) request=\d+ object=(\d+) object_size=(\d+) offset=(\d+) length=(\d+)",line)
    if m:
        f,p,o,s,a,n=m.groups()
        rows[(f,p)].append(tuple(map(int,(o,s,a,n))))
    m=re.search(r"MA2047 row family=(\w+) pattern=(\w+) requests=(\d+) extents=(\d+) native_gets=(\d+) native_wire=(\d+)",line)
    if m:
        f,p,requests,extents,g,w=m.groups()
        actual[(f,p)]=tuple(map(int,(requests,extents,g,w)))
assert set(rows)==set(actual) and len(actual)==6
print("family,pattern,budget_kib,page_kib,signed_requests,extents,actual_stock_gets,actual_stock_wire,demand_bytes,model_gets,model_wire,model_hits,model_misses,model_resident")
for key,data in rows.items():
    assert len(data)==actual[key][1]
    for cap in (256,1024,4096):
        for kb in (4,8,16,32,64):
            print(",".join(map(str,(*key,cap,kb,*actual[key],*replay(data,kb<<10,cap<<10)))))
