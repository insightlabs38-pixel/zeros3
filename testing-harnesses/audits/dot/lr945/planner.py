"""Finite contiguous partitions, with an independent shared egress control.
Times in ms, byte sizes in KiB. No production observations."""
from itertools import product
from math import ceil

def sum_bytes(plan):
    return sum(b-a for a,b in plan)

def plans(atoms, maxspan=256, maxextra=64):
    def walk(i, remain, path):
        if i==len(atoms):
            yield tuple(path)
            return
        a, _, dom=atoms[i]
        inner=0
        for j in range(i,len(atoms)):
            l,b,d=atoms[j]
            inner+=b-l
            if d!=dom or b-a>maxspan or b-a-inner>remain:
                break
            yield from walk(j+1,remain-(b-a-inner),path+[(a,b)])
    yield from walk(0,maxextra,[])

def brute(atoms, maxspan, maxextra):
    out=set()
    for mask in range(1<<(len(atoms)-1)):
        cuts=[0]+[i for i in range(1,len(atoms)) if mask>>(i-1)&1]+[len(atoms)]
        groups=[atoms[i:j] for i,j in zip(cuts,cuts[1:])]
        if any(len({d for _,_,d in g})!=1 for g in groups):
            continue
        q=tuple((g[0][0],g[-1][1]) for g in groups)
        if max(b-a for a,b in q)>maxspan:
            continue
        if sum_bytes(q)-sum(b-a for a,b,_ in atoms)<=maxextra:
            out.add(q)
    return out

def shared(plan, p, delay, rate):
    # Ready flows get equal shares of one byte budget. No transmission
    # before per-request setup is done. FIFO admission; completion releases slots.
    active=[]
    todo=iter(b-a for a,b in plan)
    t=0.
    def admit(n):
        for _ in range(n):
            size=next(todo,None)
            if size is None:
                break
            active.append([t+delay,float(size)])
    admit(p)
    while active:
        running=[job for job in active if job[0]<=t+1e-8]
        d0=min((ready-t for ready,rem in active if ready>t+1e-8),default=float('inf'))
        speed=rate/len(running) if running else 0
        d1=min((job[1]/speed for job in running),default=float('inf')) if speed else float('inf')
        step=min(d0,d1)
        assert step>=0 and step<float('inf')
        for job in running:
            job[1]-=speed*step
        t+=step
        keep=[job for job in active if job[1]>1e-8]
        n=len(active)-len(keep)
        active=keep
        admit(n)
    return t

def proxy(plan,p,delay,rate):
    s=[delay+(b-a)/rate for a,b in plan]
    return sum(s)/p+(1-1/p)*max(s)

def estimate(plan,p,delay,rate):
    return max(delay+sum_bytes(plan)/rate, proxy(plan,p,delay,rate))

def greedy(atoms,maxspan,maxextra,gap=16):
    ans=[]
    left,end,domain=atoms[0]
    for a,b,d in atoms[1:]:
        extra=a-end
        if d==domain and b-left<=maxspan and extra<=min(maxextra,gap):
            maxextra-=extra;end=b
        else:
            ans.append((left,end));left,end,domain=a,b,d
    return tuple(ans+[(left,end)])

def shapes():
    from random import Random
    rng=Random(945)
    yield 'adjacent',[(a,a+16,0) for a in range(0,128,16)]
    yield 'two-stream-fence',[(a,a+16,i//4) for i,a in enumerate(range(0,160,20))]
    yield 'gap-ladder',[(a,a+16,0) for a in (0,16,36,60,92,140,220,360)]
    yield 'scatter',[(a,a+16,0) for a in (0,100,500,700,1024,2048,3400,8000)]
    for i in range(24):
        at=0;a=[]
        for j in range(8):
            w=rng.choice((4,8,16,32,64))
            a.append((at,at+w,j//4 if i%3==0 else 0))
            at+=w+rng.choice((0,1,4,8,12,24,48,96))
        yield 'mix-%02d'%i,a

def main():
    exact=lambda a,b: abs(a-b)<1e-7
    lanes={p:[] for p in (1,2,4,8)}
    witness=None
    violations=0
    for (name,atoms),p,delay,rate,extra in product(shapes(),lanes,(2,10),(4,64),(0,16,64)):
        plain=tuple((a,b) for a,b,_ in atoms)
        qs=list(plans(atoms,256,extra))
        g=greedy(atoms,256,extra)
        assert plain in qs and g in qs
        assert set(qs)==brute(atoms,256,extra) and len(qs)==len(set(qs))
        assert all(sum_bytes(c)<=sum_bytes(plain)+extra and all(b-a<=256 for a,b in c) for c in qs)
        lookup={c:shared(c,p,delay,rate) for c in qs}
        assert all(v+1e-7>=delay+sum_bytes(c)/rate for c,v in lookup.items())
        if p==1:
            assert all(exact(v,delay*len(c)+sum_bytes(c)/rate) for c,v in lookup.items())
        if p>=len(atoms):
            assert all(exact(v,delay+sum_bytes(c)/rate) for c,v in lookup.items())
        choose=lambda fn:min(qs,key=lambda c:(round(fn(c),9),sum_bytes(c),len(c),c))
        oracle=choose(lookup.__getitem__)
        h=choose(lambda c:proxy(c,p,delay,rate))
        j=choose(lambda c:estimate(c,p,delay,rate))
        # Offline upper bound from a fixed small shortlist, not an implementable
        # router without an estimate of available aggregate bandwidth.
        shortlist={plain,g,h,j,choose(lambda c:sum_bytes(c)+delay*rate*len(c)),
                   choose(lambda c:max(b-a for a,b in c))}
        shortlist_best=min(shortlist,key=lambda c:(lookup[c],sum_bytes(c),len(c),c))
        values=[lookup[c] for c in (plain,g,h,j,shortlist_best,oracle)]
        extra_k=[sum_bytes(c)-sum_bytes(plain) for c in (plain,g,h,j,shortlist_best,oracle)]
        violations+=sum(v>proxy(c,p,delay,rate)+1e-7 for c,v in lookup.items())
        lanes[p].append([x/values[-1] for x in values])
        score=(values[2]/values[-1], values[2]-values[-1])
        if witness is None or score>witness[0]:
            witness=(score,name,p,delay,rate,extra,atoms,values,extra_k,h,j,oracle)
    for p,x in lanes.items():
        print('slots=%d cells=%d (separate fixed-gap WaRP shared-floor shortlist reference)' %(p,len(x)))
        for k,y in enumerate(zip(*x)):
            z=sorted(y);print(' arm=%d mean=%.5f p95=%.5f max=%.5f >1%%=%d' %
                (k,sum(z)/len(z),z[ceil(len(z)*.95)-1],z[-1],sum(v>1.01 for v in z)))
    print('shared-model exceeds independent proxy on %d candidate evaluations'%violations)
    print('worst witness ratio/name/slots/setup/rate/cap/atoms/times/extra/warp/floor/exact:',witness)

if __name__=='__main__':main()
