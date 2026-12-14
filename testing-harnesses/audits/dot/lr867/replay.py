"""Reference planner, deliberately bounded to at most 12 intervals per cohort."""
import argparse, heapq, json, random, statistics
from itertools import product
from pathlib import Path

MB=1<<20
CAP=4*MB
GAP=16<<10

def legal(a,i,j):
    if j==i+1: return True
    g=a[i:j]
    span=g[-1][2]-g[0][1]
    useful=sum(r-l for _,l,r in g)
    return (all(x[0]==g[0][0] for x in g) and span<=CAP
            and span-useful<=useful//100
            and all(0<=y[1]-x[2]<=GAP for x,y in zip(g,g[1:])))

def spans(a, edges):
    assert edges[0][0]==0 and edges[-1][1]==len(a)
    assert all(x[1]==y[0] for x,y in zip(edges,edges[1:]))
    assert all(legal(a,i,j) for i,j in edges)
    return tuple(a[j-1][2]-a[i][1] for i,j in edges)

def plans(a,i=0):
    if i==len(a):
        yield ()
    else:
        for j in range(i+1,len(a)+1):
            for tail in plans(a,j) if legal(a,i,j) else ():
                yield ((i,j),)+tail

def greedy(a):
    ans=[]; i=0
    while i<len(a):
        j=i+1
        while j<len(a) and legal(a,i,j+1): j+=1
        ans.append((i,j));i=j
    return tuple(ans)

def fifo(sizes,w,delay,bw,split=None):
    q=[0.]*w
    for i,n in enumerate(sizes):
        t=heapq.heappop(q)+delay(i,split)+n/bw
        heapq.heappush(q,t)
    return max(q)

def shared(sizes,w,delay,bw,split=None):
    jobs=[]; next_id=0; t=0.
    while jobs or next_id<len(sizes):
        while len(jobs)<w and next_id<len(sizes):
            jobs.append([t+delay(next_id,split), float(sizes[next_id])]);next_id+=1
        active=[j for j in jobs if j[0]<=t+1e-9]
        at=min((j[0] for j in jobs if j[0]>t+1e-9),default=float('inf'))
        done=min((t+j[1]*len(active)/bw for j in active),default=float('inf'))
        new_t=min(at,done)
        assert new_t>=t and new_t<float('inf')
        if active:
            for j in active: j[1]-=(new_t-t)*bw/len(active)
        jobs=[j for j in jobs if j[1]>1e-5]
        t=new_t
    return t

def layout(seed,family):
    rng=random.Random(seed);a=[];p=0
    for i in range(12):
        if i%6==0:p=0
        if family=='dense': size=rng.randrange(650,1200)*1024; pad=rng.randrange(1,5)*512
        elif family=='uneven': size=rng.randrange(1450,2300)*1024 if i%3==0 else rng.randrange(35,250)*1024;pad=rng.randrange(1,21)*512
        elif family=='sparse': size=rng.randrange(100,950)*1024; pad=rng.randrange(90,750)*1024
        else: raise ValueError(family)
        a.append((i//6,p,p+size));p+=size+pad
    return a

def observed(path):
    a=[]
    for line in path.read_text().splitlines():
        d={k:int(v) for k,v in (x.split('=') for x in line.split())}
        assert d['ordinal']==len(a) and 0<=d['start']<d['end']<=d['object_size']
        x=(d['object'],d['start'],d['end'])
        if a and x[0]==a[-1][0]: assert a[-1][2]<=x[1]
        a.append(x)
    assert len(a)==12
    return a

def summary(ratios):
    a=sorted(ratios)
    return dict(cases=len(a),median=round(statistics.median(a),5),worst=round(max(a),5),wins=sum(x<.99 for x in a),losses=sum(x>1.01 for x in a))

def run(rows):
    out={}
    for family,a in rows:
        allspans=[spans(a,p) for p in plans(a)]
        assert len(a)<=12 and allspans
        plain=spans(a,tuple((i,i+1) for i in range(len(a))))
        greedyspans=spans(a,greedy(a))
        assert greedyspans in allspans and plain in allspans
        for w,dt,r in product((1,2,4),(2,12,40),(20,150,800)):
            bw=r*MB/1000
            # Choose once from a stationary, independent-worker model.
            # Keep overfetch explicit in the tie break. Include the full
            # retrospective oracle's timing only as opportunity, not selection.
            stationary=lambda i,s:dt
            est=lambda b:fifo(b,w,stationary,bw)
            chosen=min(allspans,key=lambda b:(round(est(b),9),sum(b),len(b),b))
            assert est(chosen)<=min(est(plain),est(greedyspans))+1e-7
            for shape in ('stable','rises','falls'):
                during=lambda i,s:dt if i<2 or shape=='stable' else (max(dt,40) if shape=='rises' else min(dt,2))
                for func in (fifo,shared):
                    f=lambda b:func(b,w,during,bw)
                    base=f(min((plain,greedyspans),key=est))
                    key=':'.join((family,shape,func.__name__))
                    cell=out.setdefault(key,([],[],[]))
                    cell[0].append(f(chosen)/base)
                    cell[1].append(f(greedyspans)/f(plain))
                    cell[2].append(min(map(f,allspans))/base)
    return {key:dict(stationary_plan=summary(v[0]),fixed_greedy=summary(v[1]),retrospective_floor=summary(v[2])) for key,v in sorted(out.items())}
def main():
    p=argparse.ArgumentParser();p.add_argument('--signed',type=Path);args=p.parse_args()
    unit=lambda i,s:1
    assert fifo((10,10),2,unit,10)==2 and shared((10,10),2,unit,10)==3
    assert shared((10,10),1,unit,10)==4
    fixture=[]
    if args.signed:
        a=observed(args.signed)
        fixture += [('signed-dense',a),('signed-sparse',a[::2])]
    rows=fixture+[(f,layout(seed,f)) for f in ('dense','uneven','sparse') for seed in range(16)]
    print(json.dumps(run(rows),indent=2))
if __name__=='__main__':main()
