"""Pinned/censored reachability and bounded lifetime stream model, no I/O timing."""
from itertools import combinations, product
from random import Random
from collections import defaultdict,Counter
from bisect import bisect_left
from math import inf

def tables(hist):
    ages=sorted(hist)
    mass=[0]; area=[0]
    for age in ages:
        w=hist[age]
        mass.append(mass[-1]+w)
        area.append(area[-1]+age*w)
    def cost(a,b):
        return (mass[b]-mass[a])*ages[b-1]-(area[b]-area[a])
    return ages,mass,cost

def exact(hist,k):
    ages,_,cost=tables(hist)
    n=len(ages);k=min(n,k)
    layer={0:(0,())}
    for j in range(1,k+1):
        layer={b:min((val+cost(a,b),cuts+(b,)) for a,(val,cuts) in layer.items() if a<b)
               for b in range(j,n-(k-j)+1)}
    val,cuts=layer[n]
    return val,tuple(ages[b-1] for b in cuts[:-1])

def coordinate(hist,k):
    ages,mass,cost=tables(hist)
    n=len(ages);k=min(k,n);cuts=[0]
    for i in range(1,k):
        e=min(n-(k-i),max(cuts[-1]+1,bisect_left(mass,mass[-1]*i/k)))
        cuts.append(e)
    cuts.append(n)
    initial=sum(cost(a,b) for a,b in zip(cuts,cuts[1:]))
    while True:
        changed=False
        for j in range(1,k):
            a,b,c=cuts[j-1:j+2]
            v,i=min((cost(a,m)+cost(m,c),m) for m in range(a+1,c))
            if v<cost(a,b)+cost(b,c):
                cuts[j]=i;changed=True
        if not changed:
            break
    return initial,sum(cost(a,b) for a,b in zip(cuts,cuts[1:])),tuple(ages[b-1] for b in cuts[1:-1])

def brute(hist,k):
    ages,_,cost=tables(hist)
    n=len(ages);k=min(k,n)
    return min(sum(cost(a,b) for a,b in zip((0,)+c,c+(n,))) for c in combinations(range(1,n),k-1))

def check():
    count=0; misses=0; worst=(0,None)
    for n in range(2,8):
        for weights in product((1,2,4),repeat=n):
            hist=dict(zip((i*i for i in range(n)),weights))
            for k in range(1,min(4,n)+1):
                e,_=exact(hist,k)
                q,c,_=coordinate(hist,k)
                assert e==brute(hist,k) and q>=c>=e
                count+=1
                misses+=c>e
                if c-e>worst[0]:
                    worst=(c-e,(hist,k,c,e))
    return count,misses,worst

def fixture(seed,shift):
    r=Random(seed)
    out=[]
    for i in range(960):
        release=r.choices((2,5,10,22,45,100),(40,25,13,10,8,4))[0]
        if shift and i%3==0:
            release=r.choice((22,45,100))
        # They are bytes of one unique record, not one count for each ref.
        bytes_=r.choice((4,4,8,16,32))
        horizon=inf if i%29==0 else r.choice((1,2,2,5,22,45))
        truth=max(release,horizon)
        origin=release
        predicted=max(release,r.choice((1,2,2,5,10,22)))
        out.append((bytes_,origin,predicted,truth))
    return out

def aggregate(rows,col,only_finite):
    hist=Counter()
    for w,*x in rows:
        if only_finite and x[-1]==inf:
            continue
        hist[x[col]]+=w
    return hist

def evaluate(rows,cuts,field,pack_limit=256,pin_visibility=1):
    # Every packed group is closed deterministically with original arrival
    # order within each policy's stream. No migration or early overwrite.
    group=defaultdict(list)
    held=[]
    for i,(w,*f) in enumerate(rows):
        if f[-1]==inf and i%pin_visibility==0: # visible pin class
            held.append(w)
        else:
            group[bisect_left(cuts,f[field])].append((w,f[-1]))
    deficit=delay=rewritten=0
    final_dead=sum(sum(w for w,t in lane) for lane in group.values())
    packs=[]
    for x in group.values():
        pack=[]; total=0
        for w,t in x:
            if pack and total+w>pack_limit:
                packs.append(pack);pack=[];total=0
            pack.append((w,t));total+=w
        deficit+=pack_limit-total if pack else 0
        if pack:
            packs.append(pack)
    for pack in packs:
        end=min(128,max(t for _,t in pack))
        delay+=sum(w*(end-t) for w,t in pack if t<inf)
        # Separate fixed early reclamation epoch: charge a rewrite only
        # for partially dead packs. No optimized cleanup ordering.
        dead=sum(w for w,t in pack if t<=22)
        if 0<dead<sum(w for w,_ in pack):
            rewritten+=sum(w for w,t in pack if t>22)
    assert final_dead+sum(held)==sum(w for w,*_ in rows)
    return delay,deficit,rewritten,len(packs),sum(held)

def main():
    print('independent exact comparisons, coordinate misses and worst additive witness',check())
    train=fixture(947,False)
    print('exact finite histogram (not packed-replay objective)')
    for k in range(1,6):
        h=aggregate(train,2,True)
        e,ex=exact(h,k)
        q,c,co=coordinate(h,k)
        print(k,'quantile/coordinate/exact',q,c,e,'coordinate/exact bounds',co,ex)
    print('policy (deferred-dead KiB*epoch, unused-open KiB, survivor rewrite KiB at epoch 22, packs, held KiB)')
    for shift,seed in product((False,True),(948,949,950)):
        r=fixture(seed,shift)
        print('shift',shift,'seed',seed)
        for k in (1,2,3,5):
            # Price known near-term prediction separately from current (unavailable) final release.
            prior=aggregate(train,2,True)
            _,cuts=exact(prior,k)
            print(k,*(evaluate(r,cuts,field) for field in (0,1,2)),
                  'partial-pin-visibility',evaluate(r,cuts,1,pin_visibility=3))
if __name__=='__main__':main()
