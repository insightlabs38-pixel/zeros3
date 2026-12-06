#!/usr/bin/env python3
"""Score planner models over native proposed windows and synthetic co-demands.
Costs are modeled, never asserted as network timelines or actual cache fills.
"""
from collections import Counter, defaultdict
from itertools import product
from pathlib import Path
from statistics import median
import random
import sys

PAGE = 16 << 10

def norm(a, size):
    out = []
    for lo, hi in sorted(a):
        lo, hi = max(lo, 0)//PAGE, (min(size, hi)+PAGE-1)//PAGE
        if hi <= lo:
            continue
        if out and out[-1][1] >= lo:
            out[-1] = (out[-1][0], max(out[-1][1], hi))
        else:
            out.append((lo, hi))
    return out

def split(a, cap):
    return [(x, min(b,x+cap)) for i,b in a for x in range(i,b,cap)]

def stock(a, size, gap, cap):
    z=[]
    for l,h in sorted(a):
        if z and l <= z[-1][1]+gap:
            z[-1]=(z[-1][0],max(z[-1][1],h))
        else:
            z.append((l,h))
    # Cold cache: the first group owns any rounded overlap. Separate
    # submissions that merely touch do not share the same range GET.
    groups=[]
    end=0
    for l,h in z:
        for a,b in norm([(l,h)],size):
            a=max(a,end)
            if a<b:groups.append((a,b))
            end=max(end,b)
    return split(groups,cap)

def score(a, penalty, concurrency):
    cs = [penalty+r-l for l,r in a]
    return (sum(cs)+(concurrency-1)*max(cs,default=0),sum(r-l for l,r in a),len(a))

def oracle(a, cap, penalty, P, extra):
    """Find exact smallest modeled score given the cap and overfetch budget.
    Paging already deduplicated. Keep a Pareto state for useful/waste bytes
    under each candidate bottleneck. Tie break by bytes then requests."""
    n=len(a)
    if not n:return []
    useful=[0]
    for l,r in a: useful.append(useful[-1]+r-l)
    widths=sorted({a[j][1]-a[i][0] for i in range(n) for j in range(i,n) if a[j][1]-a[i][0]<=cap})
    best=None
    for maxw in widths:
        dp=[{} for _ in range(n+1)]
        dp[0][0]=(0, [])
        for j in range(1,n+1):
            for i in range(j-1,-1,-1):
                w=a[j-1][1]-a[i][0]
                if w>maxw:break
                excess=w-useful[j]+useful[i]
                for x,(total,path) in dp[i].items():
                    nx=x+excess
                    nw=total+w+penalty
                    prev=dp[j].get(nx)
                    if nx<=extra and (prev is None or prev[0]>nw):
                        dp[j][nx]=(nw,path+[(a[i][0],a[j-1][1])])
        for total,path in dp[n].values():
            v=score(path,penalty,P)
            if best is None or v<best[0]:best=v,path
    return None if best is None else best[1]

def enum(a, cap, penalty, P, extra):
    incumbent=None
    for flags in product([False, True],repeat=max(0,len(a)-1)):
        if not a:return []
        out=[a[0]]
        for item,cut in zip(a[1:],flags):
            if cut:out.append(item)
            else:out[-1]=(out[-1][0],item[1])
        if max(r-l for l,r in out)>cap:continue
        if sum(r-l for l,r in out)-sum(r-l for l,r in a)>extra:continue
        grade=score(out,penalty,P)
        if incumbent is None or grade<incumbent[0]:incumbent=(grade,out)
    return None if incumbent is None else incumbent[1]

def qual():
    rng=random.Random(581007)
    for _ in range(4096):
        a=[]; end=0
        for j in range(rng.randrange(1,9)):
            lo=end+rng.randrange(1,10)
            end=lo+rng.randrange(1,11);a.append((lo,end))
        cap = rng.randrange(1,41)
        pen,P,extra = rng.randrange(1,24), rng.choice((1,2,4,8)), rng.randrange(36)
        x,y=oracle(a,cap,pen,P,extra),enum(a,cap,pen,P,extra)
        assert (x is None)==(y is None) and (x is None or score(x,pen,P)==score(y,pen,P)),(a,cap,pen,P,extra,x,y)
    print("ORACLE80\t4096\texact-cost ties and feasibility match exhaustive partition enumeration")

def run(log):
    cases = []
    byq = Counter()
    counts = Counter()
    for l in Path(log).read_text().splitlines():
        x=l.split('\t')
        if x[0]!='W80':continue
        q,size,gap,piece = map(int,x[1:5])
        spans=[tuple(map(int,y.split(':'))) for y in x[5:]]
        a=norm(spans,size)
        counts[len(a)]+=1
        byq[q]+=1
        if 2<=len(a)<=32:
            cases.append(("native",size,gap,piece,spans))
    print("TRACE80",sum(counts.values()),len(byq),dict(sorted(counts.items())),sep="\t")
    rng=random.Random(166801)
    # Controlled co-demand expansion. Page positions and widths deliberately
    # differ from streaming queries; these are not observed production windows.
    for shape in ("clustered","strided","fragmented"):
        for _ in range(160):
            spans=[];end=rng.randrange(32)*PAGE
            for j in range(rng.randrange(5,15)):
                gap=rng.choice((1,1,2,4)) if shape=="clustered" else rng.randint(8,20) if shape=="strided" else rng.randint(1,60)
                lo=end+gap*PAGE
                end=lo+rng.randint(1,5)*PAGE
                spans.append((lo+rng.randrange(1,4096),end-rng.randrange(1,4096)))
            cases.append((shape,32<<20,256<<10,8<<20,spans))
    print("family\tmode\tp\tn\treads\tpages\tuseful\tobjective_median")
    out=defaultdict(list)
    for tag,size,gap,piece,spans in cases:
        cap=max(1,piece//PAGE)
        a=norm(spans,size)
        useful=sum(r-l for l,r in a)
        a=split(a,cap)
        if len(a)>32:continue
        for concurrency in (1,4,8):
            penalty=max(1,gap//PAGE)
            trials={"stock":stock(spans,size,gap,cap),"zero":stock(spans,size,0,cap),
                    "tight":oracle(a,cap,penalty,concurrency,useful//8),
                    "loose":oracle(a,cap,penalty,concurrency,useful//2)}
            for flag,plan in trials.items():
                if plan is None:continue
                v,b,r=score(plan,penalty,concurrency)
                seen={i for l,h in plan for i in range(l,h)}
                assert all(i in seen for l,h in a for i in range(l,h))
                out[tag,flag,concurrency].append((r,b,useful,v))
    for (tag,mode,P),records in sorted(out.items()):
        r,b,u,v=zip(*records)
        print(tag,mode,P,len(records),sum(r),sum(b),sum(u),median(v),sep='\t')

if __name__=="__main__":
    qual()
    if len(sys.argv)>1:run(sys.argv[1])
