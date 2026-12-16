#!/usr/bin/env python3
"""Replay exact recorded Arrow extents over hypothetical authenticated leaves.
Model source demand only; neither compressed storage nor actual ZeroS3 I/O."""
import collections, hashlib, json, statistics, sys
from pathlib import Path
data=Path(sys.argv[1])
assert hashlib.sha256(data.read_bytes()).hexdigest()==sys.argv[2]
rows=list(map(json.loads,data.read_text().splitlines()))
assert len(rows)==48 and all(r['result_exact'] for r in rows)
assert len({(r['fixture'],r['pre_buffer'],r['action']) for r in rows})==48
def replay(r,width,budget):
    n=r['object_size']
    cache=collections.OrderedDict()
    used=0
    phases=[]
    for extents in (r['extents_open'],r['extents_query']):
        count,fetch=0,0
        for a,s in extents:
            assert 0<=a<=a+s<=n
            if not s:continue
            for k in range(a//width,(a+s-1)//width+1):
                span=min(width,n-k*width)
                if k in cache:
                    cache.move_to_end(k)
                    continue
                count+=1
                fetch+=span
                if span>budget:continue
                while used+span>budget:
                    used-=cache.popitem(last=False)[1]
                cache[k]=span
                used+=span
        phases.append((count,fetch))
    return phases
for b in (0,64<<10,512<<10):
    print('budget',b)
    print('leaf projection geometry rows open_fetch query_fetch query_leaf_misses query_median_bytes')
    for w in (4<<10,16<<10,32<<10,64<<10,128<<10):
        for pa in (False,True):
            for action in ('first','ends'):
                group=[r for r in rows if r['pre_buffer']==pa and r['action']==action]
                vals=[replay(r,w,b) for r in group]
                x=sum(v[0][1] for v in vals)
                y=sum(v[1][1] for v in vals)
                z=sum(v[1][0] for v in vals)
                print(w,'coalesced' if pa else 'plain',action,len(group),x,y,z,
                      round(statistics.median(v[1][1] for v in vals)))
    print('pairwise 4K versus 64K, query modeled byte saving with more leaves')
    for r in rows:
        if not r['extents_query']: continue
        _, (c0,x0)=replay(r,64<<10,b)
        _, (c1,x1)=replay(r,4<<10,b)
        if x1<x0 and c1>c0:
            print(r['fixture'],r['pre_buffer'],r['action'],x0,x1,c0,c1,(x0-x1)//(c1-c0))
