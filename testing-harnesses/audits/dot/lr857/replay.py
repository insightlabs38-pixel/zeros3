#!/usr/bin/env python3
"""Synthetic shared-program-cache isolation; counts, not latency."""
import json
import random
from collections import Counter,OrderedDict

def replay(events,cap,mode):
    lru,ghost=OrderedDict(),OrderedDict()
    bytes_used=0
    cnt=Counter()
    for role,key,size,scan in events:
        hit=key in lru
        if role=="bg" and mode=="disabled":
            hit=False
        cnt[f"{role}_{'hits' if hit else 'decodes'}"]+=1
        if role=="bg" and mode!="shared":
            continue
        if hit:
            lru.move_to_end(key)
            continue
        if not scan and key not in ghost:
            ghost[key]=True
            if len(ghost)>4096:
                ghost.popitem(last=False)
            continue
        if size>cap:
            continue
        while bytes_used+size>cap and lru:
            _,k=lru.popitem(last=False)
            bytes_used-=k
            cnt["evicted"]+=1
        lru[key]=size
        bytes_used+=size
        cnt[f"{role}_admissions"]+=1
        assert bytes_used<=cap
    return dict(cnt)

def main():
    answer={}
    for lane in ("disjoint-repeat","first-only","overlap","small-background"):
        rng=random.Random(857)
        events=[]
        for i in range(20000):
            if i%3==0:
                k=int(rng.random()**2*48)
                role="fg"
                scan=i%21==0
            else:
                role="bg"
                scan=False
                if lane=="overlap" and i%9!=0:
                    k=int(rng.random()**2*48)
                elif lane=="disjoint-repeat":
                    k=48+(i%480)
                elif lane=="first-only":
                    k=100000+i
                else:
                    k=48+i%64
            size=((k*2654435761%27)+8)*(4<<10)
            events.append((role,k,size,scan))
        answer[lane]={str(mib):{m:replay(events,mib<<20,m) for m in ("shared","probe","disabled")} for mib in (2,16)}
    print(json.dumps(answer,indent=2))
if __name__=="__main__":
    main()
