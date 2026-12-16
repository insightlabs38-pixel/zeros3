"""Normalized byte-week cost; one rewrite maximum, fixed schedule, no I/O model."""
from itertools import product
from random import Random
import json

def cost(size,age,curve,k,r0,mindur,decision):
    '''Measure exact billed occupancy and replacement penalty, no terminal charge to keep.'''
    current=size
    n=len(curve)
    total=0.
    for step,live in enumerate(curve):
        if live==0:
            total+=current*max(0,mindur-age)
            return total
        if step==decision:
            if not 0<live<current:raise ValueError("illegal rewrite")
            total+=2*k*live+r0+current*max(0,mindur-age)
            current,age=live,0
        total+=current
        age+=1
    return total

def threshold(size,age,curve,k,r0,mindur,cap):
    for step,live in enumerate(curve):
        if live==0:return None
        remaining=min(cap,max(age+step,1))
        if live<size and (size-live)*remaining > 2*k*live+r0+size*max(0,mindur-age-step):
            return step

def hinted(size,age,curve,k,r0,mindur,cap,release):
    """Only use optional externally guaranteed expiry of the complete cohort."""
    if release is None:return threshold(size,age,curve,k,r0,mindur,cap)
    for step,live in enumerate(curve):
        if not live:return None
        if step>=release:raise ValueError("false complete-expiry guarantee")
        # Include a replacement's possible early-delete charge as well.
        remaining=min(cap,max(age+step,1),release-step)
        newpen=live*max(0,mindur-(release-step))
        if live<size and (size-live)*remaining > 2*k*live+r0+size*max(0,mindur-age-step)+newpen:
            return step

def construct(r,shape,n):
    size=r.choice((1,4,8,32,64))
    live0=size*r.choice((.08,.25,.50,.72,.91))
    if shape=='short':end=r.randrange(1,7)
    elif shape=='mixed':end=r.randrange(4,n+1)
    else:end=n
    mids=sorted({r.randrange(1,end) for _ in range(2)}) if end>2 else []
    curve=[]
    for t in range(n):
        curve.append(0. if t>=end else live0*(.62**sum(t>=m for m in mids)))
    return size,curve,end if end<n else None

def main():
    rows=[]
    for shape,k,mindur,know in product(('short','mixed','censored'),(.125,4,32),(0,4,13),(0,.5,1)):
        r=Random(f"1056:{shape}:{k}:{mindur}")
        sums=[0.]*4;c=[0]*3
        for _ in range(256):
            size,curve,release=construct(r,shape,52)
            # Right-censored cases have no evidence about post-horizon expiry.
            release_hint=release if r.random()<know else None
            age=r.choice((0,1,4,12,26,52));r0=r.choice((.05,1,4,16));h=52
            stock=threshold(size,age,curve,k,r0,mindur,h)
            hint=hinted(size,age,curve,k,r0,mindur,h,release_hint)
            direct=[None]+[t for t,l in enumerate(curve) if 0<l<size]
            price=lambda step:cost(size,age,curve,k,r0,mindur,step)
            vals=[price(None),price(stock),price(hint),min(map(price,direct))]
            assert vals[-1] <= min(vals[:3])+1e-7
            for i,val in enumerate(vals):sums[i]+=val
            c[0]+=stock!=None;c[1]+=hint!=None;c[2]+=vals[2]>vals[1]+1e-7
        rows.append(dict(shape=shape,read=k,min_weeks=mindur,hint_fraction=know,
                         keep=sums[0],df118_one_rewrite=sums[1],bounded_expiry=sums[2],
                         oracle=sums[3],stock_writes=c[0],hint_writes=c[1],hint_reverses=c[2]))
    print(json.dumps(rows,indent=2))
if __name__=='__main__':main()
