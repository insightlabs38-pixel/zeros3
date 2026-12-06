#!/usr/bin/env python3
"""Deterministic bounded checkpoint replay. Units: 100 us ref ticks.
One shared foreground queue and a background stager; foreground service
receives 40% of capacity while compute overlaps, background then receives
60%. This is a shaped contention model, not an engine or device prediction.
"""
from collections import deque
from statistics import median
from math import ceil
import random

TICK_US=100
WINDOWS=("unrestricted","baseline64","fixed16","pressure16","pressure-hold")
def pct(xs,q):
    return sorted(xs)[max(0,ceil(len(xs)*q)-1)]

def simulate(records, jobs, lane, overlap=(4,6), tickmax=200_000):
    staging=deque(records)
    incoming=deque(jobs)
    queue=deque()
    completed=[]
    window=0
    win_done=0
    windows=[]
    rem=0
    preempt_until=0
    last_pressure=-10**9
    bg_done=None
    checkpoints=0
    for t in range(tickmax):
        while incoming and incoming[0][0]<=t:
            queue.append(list(incoming.popleft()))
        busy=bool(queue)
        if busy:
            last_pressure=t
        if win_done and t<preempt_until and not busy:
            preempt_until=t
        if staging and not window and t>=preempt_until:
            fixed=lane=="fixed16"
            pressure=(lane in ("pressure16","pressure-hold") and busy)
            recent=lane=="pressure-hold" and t-last_pressure<80
            window=min(len(staging),16 if fixed or pressure or recent else 64)
            windows.append(window)
            rem=staging[0]
            win_done=0
        if queue:
            queue[0][1]-=overlap[0] if window else 10
            if queue[0][1]<=0:
                at,_=queue.popleft()
                completed.append((at,t+1-at))
        if window:
            rem-=overlap[1] if busy else 10
            if rem<=0:
                staging.popleft()
                window-=1
                if window:
                    rem=staging[0]
                else:
                    win_done=1
                    if not staging:
                        bg_done=t+1
                    elif lane!="unrestricted" and queue:
                        preempt_until=t+1+40
                        checkpoints+=1
        if bg_done is not None and not incoming and not queue:
            assert sum(windows)==len(records)
            return bg_done,windows,completed,checkpoints
    raise RuntimeError("incomplete replay")

def fixtures(shape,seed):
    r=random.Random(seed)
    records=[r.choice((6,9,12,18,35,50,62,120)) for i in range(896)]
    if shape=="tail":
        for i in range(0,len(records),47):
            records[i]*=9
    jobs=[]
    t=0
    for i in range(520):
        if shape=="burst":
            t=(i//40)*195+(i%40)*2
        elif shape=="sparse":
            t+=r.randint(22,30)
        else:
            t+=r.randint(2,6)
        jobs.append((t,r.choice((8,10,12,16,23,42))))
    return records,jobs

if __name__=="__main__":
    for p in WINDOWS:
        end,w,fg,_=simulate([10,10,10],[(0,10),(2,10)],p,(10,10))
        assert (end,w,fg)==(3,[3],[(0,1),(2,1)])
    print("shape\tseed\tfg_share\tpolicy\tbackground_us\twindows\tcheckpoint_waits\tfg_p95_us\tfg_p99_us\tfg_max_us")
    for shape in ("steady","burst","sparse","tail"):
        for seed in (8472,5204,72,91,935):
            records,jobs=fixtures(shape,seed)
            for overlap in ((4,6),(6,4),(8,2)):
                for mode in WINDOWS:
                    end,windows,out,checks=simulate(records,jobs,mode,overlap)
                    # Exact same intended foreground arrivals for every policy.
                    # Separate native analysis reports overlap counts.
                    fg=[elapsed*TICK_US for _,elapsed in out]
                    print(shape,seed,overlap[0],mode,end*TICK_US,len(windows),checks,pct(fg,.95),pct(fg,.99),max(fg),sep="\t")
