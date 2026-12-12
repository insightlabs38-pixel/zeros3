#!/usr/bin/env python3
"""Network-only, fixed-delay and aggregate fair-share bandwidth model."""
from collections import defaultdict
import heapq
import re
import sys

M=1<<20

def windows(spans, cap, gap):
    ranges=[]
    for a,b in sorted(spans):
        while a<b:
            if ranges:
                u,v=ranges[-1]
                if v<=a and a-v<=gap and a-u<cap:
                    a=min(b,u+cap)
                    ranges[-1]=(u,a)
                    continue
            end=min(b,a+cap)
            ranges.append((a,end))
            a=end
    return [b-a for a,b in ranges]

def simulate(sizes, rtt, bandwidth, slots):
    """GET consumes a slot from issue through completion. Active transfers share the link."""
    jobs=iter(sizes)
    ready=[]; active=[]; now=0.0
    def launch():
        n=next(jobs,None)
        if n is not None:
            heapq.heappush(ready,(now+rtt,float(n)))
    for _ in range(slots):launch()
    while ready or active:
        while ready and ready[0][0]<=now+1e-12:
            active.append(heapq.heappop(ready)[1])
        if not active:
            now=ready[0][0]
            continue
        each=bandwidth/len(active)
        finish=now+min(active)/each
        shifted=min(finish,ready[0][0]) if ready else finish
        active=[n-each*(shifted-now) for n in active]
        now=shifted
        done=len([n for n in active if n<0.001])
        active=[n for n in active if n>=0.001]
        for _ in range(done):launch()
    return now

def options(by_group):
    stock=[]
    for _,spans in by_group.values():
        stock.extend(windows(spans,4*M,-1))
    yield ("stock",stock,4)
    for cap,slots in [(M,4),(2*M,4),(4*M,4),(8*M,2)]:
        for gap in [0,4<<10,16<<10,64<<10]:
            jobs=[]
            for bundled,spans in by_group.values():
                baseline=windows(spans,4*M,-1)
                trial=windows(spans,cap,gap)
                # Same guards as the candidate in spirit, not a production choice.
                use=bundled and len(spans)>1 and len(trial)<len(baseline) and sum(trial)<=sum(baseline)*1.01
                jobs.extend(trial if use else baseline)
            yield (f"{cap//M}MiB-{gap}B",jobs,slots)

def selftest():
    assert abs(simulate([M],0.08,20*M,4)-0.13)<1e-8
    assert abs(simulate([M]*4,0.08,20*M,4)-0.28)<1e-8
    assert abs(simulate([M]*8,0.08,20*M,4)-0.56)<1e-8
    assert windows([(0,8),(9,16)],16,1)==[16]
    assert windows([(0,8),(9,16)],16,0)==[8,7]
    assert windows([(3,15)],6,0)==[6,6]

selftest()
if sys.argv[1:] == ["--self-test"]:
    print("window and fair-share controls passed")
    raise SystemExit
data=defaultdict(dict)
for line in open(sys.argv[1]):
    m=re.search(r"LR649 span family=(\w+) object=(\d+) bundle=(\w+) lo=(\d+) hi=(\d+)",line)
    if not m:continue
    family,i,bundle,lo,hi=m.groups()
    data[family].setdefault(int(i),(bundle=="true",[]))[1].append((int(lo),int(hi)))
assert len(data)>=2
print("family,width-gap,get_count,bytes,rtt_ms,aggregate_mib_s,slots,in_order_ms,longest_first_ms")
for family,groups in data.items():
    for name,spans,slots in options(groups):
        for delay,rate in [(0,125),(15,125),(80,125),(80,20)]:
            in_order=simulate(spans,delay/1e3,rate*M,slots)
            largest=simulate(sorted(spans,reverse=True),delay/1e3,rate*M,slots)
            print(f"{family},{name},{len(spans)},{sum(spans)},{delay},{rate},{slots},{1e3*in_order:.3f},{1e3*largest:.3f}")
