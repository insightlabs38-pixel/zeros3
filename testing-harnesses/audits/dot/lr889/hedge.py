#!/usr/bin/env python3
"""Local overlap economics for already hedge-worthy requests, not a wire simulator."""
import heapq
import itertools
import json
import random

def run(layout, trial, grouped, faults):
    rng=random.Random(909100+trial)
    n=16
    if layout=="one":
        pages=[0]*n
        times=sorted(rng.randrange(0,12) for _ in range(n))
    elif layout=="staggered":
        pages=[0]*n
        times=sorted(rng.randrange(0,180) for _ in range(n))
    elif layout=="four":
        pages=[i%4 for i in range(n)]
        times=sorted(rng.randrange(0,12) for _ in range(n))
    else:
        pages=list(range(n))
        times=sorted(rng.randrange(0,12) for _ in range(n))
    owner={p:250+(p%5)*6 for p in set(pages)}
    correlated=rng.random()<faults/2
    events=[]
    done={}
    by_page={}
    in_flight={}
    serial=itertools.count()
    def event(t,typ,identifier):
        heapq.heappush(events,(t,next(serial),typ,identifier))
    for i,t in enumerate(times):
        event(t+20,"eligible",i)
        event(owner[pages[i]],"owner",i)
    attempts=wins=joined=0
    while events:
        t,_,kind,key=heapq.heappop(events);p=pages[key] if kind!="hedge" else None
        if kind=="owner":
            done.setdefault(key,t)
        elif kind=="eligible":
            if key in done:continue
            if grouped and p in by_page:
                in_flight[by_page[p]][1].append(key)
                joined+=1
                continue
            if len(in_flight)>=2:continue
            h=attempts
            attempts+=1
            lo,payload=t,82+rng.randrange(0,18)
            success=not correlated and rng.random()>=faults
            in_flight[h]=(p,[key],success)
            if grouped:by_page[p]=h
            event(min(lo+payload,owner[p]),"hedge",h)
            # An owner-first hedge never returns data from this event.
            if lo+payload>=owner[p]:in_flight[h]=(p,[key],False)
        else:
            p,recipients,success=in_flight.pop(key)
            if grouped:del by_page[p]
            if success:
                for i in recipients:
                    if i not in done:
                        done[i]=t
                        wins+=1
    assert len(done)==n and not in_flight and max(done.values())<=max(owner.values())
    overhead=attempts*(16<<10)
    return overhead,wins,joined,[done[i]-t for i,t in enumerate(times)]

def summarize(layout,faults,grouped):
    n=800; bytes_sum=wins=joined=0; tails=[]
    for trial in range(n):
        b,w,j,ls=run(layout,trial,grouped,faults)
        bytes_sum+=b;wins+=w;joined+=j
        tails.extend(ls)
    assert len(tails)==n*16
    tails.sort()
    return dict(layout=layout,grouped=grouped,independent_failure=faults,
                trials=n,readers=len(tails),bytes_per_burst=bytes_sum/n,hedge_served=wins,
                joined=joined,p50_ms=tails[len(tails)//2-1],p95_ms=tails[len(tails)*95//100-1])

for layout in ("one","staggered","four","spread"):
    for faults in (0,.05,.25):
        for grouped in (False,True):
            print(json.dumps(summarize(layout,faults,grouped),sort_keys=True))
