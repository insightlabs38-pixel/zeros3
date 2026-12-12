#!/usr/bin/env python3
"""Cross-check exact flat cursor semantics and count hypothetical roster builds."""
from bisect import bisect_right
import csv, random, sys

cap=4096
page=128
rng=random.Random(733)
policies=('global','bucket','bucket-twohit','none')

def run(lane):
    state={k:{(f'{i//3:05d}',f'{i:09d}') for i in range(3000)} for k in ('a','b')}
    epoch=0
    version={k:0 for k in state}
    entry={m:{} for m in policies}
    hit={m:0 for m in policies}; build={m:0 for m in policies}
    hitsSinceGen={}; last=('','')
    alloc={m:0 for m in policies}

    def change(bucket, step):
        nonlocal epoch
        state[bucket].remove(min(state[bucket]))
        last_id=f'{100000+step:09d}'
        state[bucket].add((f'{9000+step//7:05d}',last_id))
        epoch+=1;version[bucket]+=1

    for i in range(160):
        if lane=='local-churn': change('a',i)
        elif lane=='other-churn':change('b',i)
        elif lane=='bursts' and i%7==0:change('a',i)
        if lane=='alternating':
            bucket='a' if i%2==0 else 'b'
        else:
            bucket='a'
        if i%19==0:last=('','')
        elif i%23==0:last=(f'{rng.randrange(900):05d}','')
        host=sorted(state[bucket])
        marker=last if last[1] else (last[0],chr(0x10ffff))
        # Resume strictly after the exact pair; key-only skips all IDs for it.
        offset=bisect_right(host,marker)
        want=host[offset:offset+page+1]
        for m in policies:
            gen=epoch if m=='global' else version[bucket]
            saved=entry[m].get(bucket)
            traceKey=(bucket,gen)
            if m=='bucket-twohit':reused=hitsSinceGen.get(traceKey,0)>0
            else:reused=True
            if saved and saved[0]==gen:
                hit[m]+=1
                data=saved[1]
            else:
                build[m]+=1
                data=sorted(state[bucket])
                if m!='none' and reused and len(data)<=cap:
                    entry[m][bucket]=(gen,data)
                    alloc[m]=max(alloc[m],sum(len(e[1])*8 for e in entry[m].values()))
            if m=='bucket-twohit':hitsSinceGen[traceKey]=hitsSinceGen.get(traceKey,0)+1
            x=bisect_right(data,marker)
            assert data[x:x+page+1]==want,(i,m,bucket)
        last=want[page-1] if len(want)>page else ('','')
    return hit,build,alloc

w=csv.writer(sys.stdout,lineterminator='\n')
w.writerow(('lane','policy','cache_hits','roster_materializations','peak_pointer_bytes_floor'))
for lane in ('stable','local-churn','other-churn','bursts','alternating'):
    h,b,a=run(lane)
    for m in policies:w.writerow((lane,m,h[m],b[m],a[m]))
