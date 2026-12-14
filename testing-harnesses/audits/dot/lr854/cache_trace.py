#!/usr/bin/env python3
"""Replay a hypothetical exact offset roster, not a read/proof bypass."""
from collections import OrderedDict
import json
import random

def make_rows(seed,n):
    r=random.Random(seed)
    return [tuple(r.randrange(1<<58) for _ in range(8 if i%3==0 else 128+(i%7)*64)) for i in range(n)]

def replay(name,seed,capacity=256<<10):
    r=random.Random(seed+123)
    rows=make_rows(seed,256)
    cache=OrderedDict()
    pending=OrderedDict()
    used=peak=checked=slow=fast=exact=assembled=0
    gen=0
    for i in range(12000):
        if (name=='fast-generation' and i%48==0) or (name!='fast-generation' and i%3000==0):
            gen+=1
            cache.clear()
            pending.clear()
            used=0
        if name in ('hot-repeat','fast-generation') and r.random()<.94:
            k=r.choice([1,2,4,5])
        elif name=='rotating':
            block=(i//224)%8
            k=block*32+r.randrange(32)
        elif name=='small-history':
            k=3*r.randrange(85)
        else:
            k=r.randrange(len(rows))
        data=rows[k]
        needle=data[r.randrange(len(data))] if i%7 else -1
        want=data.index(needle) if needle in data else -1
        checked+=len(data)
        key=(gen,k)
        if key in cache:
            charge,tab=cache.pop(key)
            cache[key]=(charge,tab)
            got=tab.get(needle,-1)
            fast+=1
        else:
            slow+=len(data)
            got=want
            if len(data)>=64:
                if key in pending:
                    del pending[key]
                    # Model packed ID and exact offset, plus row metadata.
                    # Actual Go map overhead is not claimed by this charge.
                    charge=64+20*len(data)
                    while cache and used+charge>capacity:
                        _,(released,_)=cache.popitem(last=False)
                        used-=released
                    if charge<=capacity:
                        tab={}
                        assembled+=len(data)
                        for j,v in enumerate(data):
                            tab.setdefault(v,j)
                        cache[key]=(charge,tab)
                        used+=charge
                        peak=max(peak,used)
                else:
                    if len(pending)>=128:
                        pending.popitem(last=False)
                    pending[key]=None
        assert got==want
        exact+=1
    return dict(lookups=exact,hits=fast,baseline_records=checked,roster_scan_records=slow,roster_assembly_records=assembled,roster_total_work_records=slow+assembled,peak_modeled_offset_bytes=peak)

if __name__=='__main__':
    print(json.dumps({name:replay(name,854) for name in ('hot-repeat','uniform-spread','rotating','fast-generation','small-history')},indent=2))
