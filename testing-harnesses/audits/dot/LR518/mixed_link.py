"""Work-conserving versus reserved request admission. Deterministic model, no WAN forecasts."""
from dataclasses import dataclass
from collections import deque
import heapq
import random

MiB=1<<20
KiB=1<<10
SLOTS=8

@dataclass(frozen=True)
class Request:
    ident:int
    arrival:float
    size:int
    demand:bool

def simulate(requests,bw,rtt,policy):
    bulk=deque()
    demand=deque()
    fifo=deque()
    active={}
    delay=[]
    responding={}
    done={}
    i=0;t=0.
    peak=0
    streak=0
    last_demand=-float("inf")
    bulk_limit=7 if policy=="reserve1" else 6 if policy=="reserve2" else 8
    cap=max(4*MiB,min(64*MiB,2*bw*rtt)) if policy=="credit" else float("inf")
    def queue(q):
        nonlocal last_demand
        if policy=="fifo":fifo.append(q)
        elif q.demand:
            demand.append(q)
            last_demand=q.arrival
        else:bulk.append(q)
    def admit():
        nonlocal peak,streak
        while len(active)<SLOTS:
            if policy=="fifo":
                if not fifo:break
                q=fifo.popleft()
            elif demand and not (policy in ("share4","warm-reserve") and bulk and streak>=4):
                q=demand.popleft()
                streak+=1
            elif bulk:
                limit=7 if policy=="warm-reserve" and not demand and t-last_demand<2*rtt else bulk_limit
                if sum(not r.demand for r in active.values())>=limit:break
                if active and sum(r.size for r in active.values())+bulk[0].size>cap:break
                q=bulk.popleft()
                streak=0
            else:break
            if q.ident in active:raise AssertionError(q.ident)
            active[q.ident]=q
            heapq.heappush(delay,(t+rtt,q.ident))
            peak=max(peak,sum(r.size for r in active.values()))
    while len(done)<len(requests):
        at=requests[i].arrival if i<len(requests) else float("inf")
        tt=delay[0][0] if delay else float("inf")
        done_at=t+min(responding.values())*len(responding)/bw if responding else float("inf")
        event=min(at,tt,done_at)
        assert event<float("inf")
        if responding:
            service=(event-t)*bw/len(responding)
            for j in responding:
                responding[j]-=service
        t=event
        for j in [k for k,n in responding.items() if n<=1e-5]:
            done[j]=t
            del active[j];del responding[j]
        while i<len(requests) and requests[i].arrival<=t:
            queue(requests[i]);i+=1
        while delay and delay[0][0]<=t:
            _,j=heapq.heappop(delay)
            responding[j]=float(active[j].size)
        admit()
    assert t+1e-8>=min(q.arrival for q in requests)+sum(q.size for q in requests)/bw
    assert len(done)==len(requests)
    lat=sorted(done[q.ident]-q.arrival for q in requests if q.demand)
    return t,lat[(len(lat)-1)*95//100] if lat else 0,peak

def workload(typ):
    rng=random.Random(518)
    widths=(1,4,8)
    b=[]
    def append(at,w,small):
        b.append(Request(len(b),at,w,small))
    for i in range(24):
        w=rng.choice(widths)*MiB
        append(i*.018 if typ=="staggered" else 0,w,False)
    if typ=="mixed":
        for k in range(96):
            append(.008+k*.011,rng.choice((16,32,64))*KiB,True)
    elif typ=="staggered":
        for k in range(24):
            for j in range(5):
                append(.016+k*.029+j*.0007,rng.choice((16,32,64))*KiB,True)
    return sorted(b,key=lambda q:(q.arrival,q.ident))

def main():
    t,p,m=simulate([Request(0,0,MiB,True)],MiB,.1,"fifo")
    assert abs(t-1.1)<1e-9 and abs(p-1.1)<1e-9 and m==MiB
    print("trace rate_MiBs rtt_ms policy completion_ms small_p95_ms reserved_payload_bytes completion_ratio p95_ratio")
    for typ in ("bulk","mixed","staggered"):
        requests=workload(typ)
        for bw,rtt in ((25,.010),(125,.040),(800,.100),(800,.010)):
            ref=simulate(requests,bw*MiB,rtt,"fifo")
            for policy in ("fifo","demand-first","reserve1","reserve2","credit","share4","warm-reserve"):
                t,p,m=simulate(requests,bw*MiB,rtt,policy)
                print(typ,bw,int(rtt*1000),policy,round(1000*t,3),round(1000*p,3),m,
                      round(t/ref[0],4),round(p/ref[1],4) if ref[1] else "-")

if __name__=="__main__":
    main()
