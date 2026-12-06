#!/usr/bin/env python3
"""Deterministic two-stage writer scheduling model, not device throughput.
Each admitted buffer is retained until both disk and hash finish. The model
keeps per-producer FIFO order in each stage, and caps in-flight buffers
separately from the Go heap/pool or each writer's current buffer.
"""
from collections import deque
from dataclasses import dataclass
from heapq import heappush,heappop
from math import ceil
import random, statistics

BUF=256<<10
@dataclass
class Job:
    arrival:int
    stages:list
    final:int

def simulate(jobs,local,global_,workers=(2,1),fair=True):
    nj=len(jobs)
    time=0;ordinal=0
    events=[]
    next_item=[0]*nj;active=[0]*nj
    ready=[False]*nj
    remaining=[len(x.stages) for x in jobs]
    done=[None]*nj
    peak=0;now_buf=0
    by_frame={}
    queues=[[deque() for _ in jobs] for _ in range(2)]
    busy=[set(),set()]
    rr=0
    def push(when,stage,j,f):
        nonlocal ordinal
        ordinal+=1
        heappush(events,(when,ordinal,stage,j,f))
    for j,job in enumerate(jobs):push(job.arrival,-1,j,-1)
    while events:
        time=events[0][0]
        while events and events[0][0]==time:
            _,_,stage,j,f=heappop(events)
            if stage<0:
                ready[j]=True
                continue
            busy[stage].remove(j)
            k=(j,f)
            by_frame[k]-=1
            if by_frame[k]==0:
                del by_frame[k];now_buf-=1
                active[j]-=1;remaining[j]-=1
                if remaining[j]==0:done[j]=time+jobs[j].final
        while now_buf<global_:
            ordering=range(nj)
            if fair:ordering=((rr+i)%nj for i in range(nj))
            j=next((j for j in ordering if ready[j] and next_item[j]<len(jobs[j].stages) and active[j]<local),None)
            if j is None:break
            rr=(j+1)%nj
            f=next_item[j];next_item[j]+=1
            for q in queues:q[j].append((time,ordinal,j,f))
            by_frame[j,f]=2;now_buf+=1;active[j]+=1
            peak=max(peak,now_buf)
        for stage in (0,1):
            while len(busy[stage])<workers[stage]:
                opts=[q[0] for j,q in enumerate(queues[stage]) if q and j not in busy[stage]]
                if not opts:break
                _,_,j,f=min(opts)
                queues[stage][j].popleft();busy[stage].add(j)
                push(time+jobs[j].stages[f][stage],stage,j,f)
    assert all(x is not None for x in done) and not by_frame and not any(active)
    assert peak<=global_
    return peak,max(done),[x-j.arrival for x,j in zip(done,jobs)]

def units():
    x=Job(0,[(2000,1000)],250)
    assert simulate([x],1,1)==(1,2250,[2250])
    x=Job(0,[(2,3),(2,3)],1)
    assert simulate([x],1,1)==(1,7,[7])
    assert simulate([x],2,2)==(2,7,[7]) # one FIFO writer keeps stages ordered
    x=Job(10,[(9,13)],5)
    assert simulate([x],1,1)==(1,28,[18])

def scenario(kind,seed):
    r=random.Random(seed)
    jobs=[]
    for j in range(16):
        if kind=="short":frames=r.choice((1,2,3,4))
        elif kind=="mixed":frames=(1,3,24,96)[j%4]
        else:frames=64
        arrival=(j//4)*1100+r.randrange(250)
        if kind=="short":arrival=r.randrange(6000)
        seq=[]
        for i in range(frames):
            h=r.randint(100,180)
            d=r.randint(70,160)
            if kind=="hash-limited":h*=5
            if kind=="disk-limited":d*=5
            if kind=="disk-tail" and (i+5*j)%23==0:d*=25
            if kind=="mixed" and i%16==0:d*=5
            seq.append((h,d))
        jobs.append(Job(arrival,seq,r.randint(200,450)))
    return jobs

def pct(x,n):
    return sorted(x)[max(0,ceil(len(x)*n)-1)]

if __name__=="__main__":
    units()
    print("workload\tseed\tpolicy\tpeak_queued_buffers\tpeak_bytes\twall_us\tshort_median_us\tp95_slowdown\twall_ratio")
    modes=(("per8",8,128,True),("per4",4,64,True),("shared16",8,16,True),("shared32",8,32,True),("shared48",8,48,True),("shared16-greedy",8,16,False))
    for shape in ("short","mixed","hash-limited","disk-limited","disk-tail"):
        for seed in (123,981,1089,5601,47519):
            jobs=scenario(shape,seed)
            solo=[simulate([Job(0,j.stages,j.final)],8,8)[1] for j in jobs]
            base=None
            for tag,l,g,f in modes:
                peak,wall,actual=simulate(jobs,l,g,fair=f)
                base=wall if base is None else base
                shorts=[t for t,j in zip(actual,jobs) if len(j.stages)<=4]
                slowdown=[x/y for x,y in zip(actual,solo)]
                print(shape,seed,tag,peak,peak*BUF,wall,statistics.median(shorts) if shorts else "-",round(pct(slowdown,.95),4),round(wall/base,4),sep="\t")
