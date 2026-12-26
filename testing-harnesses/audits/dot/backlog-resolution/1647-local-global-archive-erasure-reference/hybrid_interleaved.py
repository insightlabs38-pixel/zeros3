"""Reference local + global parity, fixed 12.5% parity budget, no native format."""
import hashlib, random, sys,time
from pathlib import Path
import numpy as np
from field_reference import K,M,PAGE,COEF,vmul,mul,inv,inverse
def matrix(groups,interleave=False):
    span=K//groups
    a=np.zeros((M,K),dtype=np.uint16)
    for r in range(groups):
        if interleave:a[r,r::groups]=1
        else:a[r,r*span:(r+1)*span]=1
    a[groups:]=COEF[:M-groups]
    return a
def encode(a,d):
    p=np.zeros((M,PAGE//2),dtype=np.uint16)
    for r,row in enumerate(a):
        for i in np.flatnonzero(row):p[r]^=vmul(int(row[i]),d[i])
    return p
def independent(a,rows,missing):
    # Select actual independent equations over GF16 without assuming a
    # structural upper bound is achieved by this coefficient construction.
    basis={};chosen=[]
    for r in rows:
        v=a[r,missing].copy()
        for c,b in sorted(basis.items()):
            if v[c]:v^=vmul(int(v[c]),b)
        ix=np.flatnonzero(v)
        if not len(ix):continue
        c=int(ix[0]);basis[c]=vmul(inv(int(v[c])),v);chosen.append(r)
        if len(chosen)==len(missing):break
    return chosen
def decode(a,groups,d,p,lost):
    missing=sorted(x for x in lost if x<K)
    out=d.copy();out[missing]=0
    if not missing:return out,0,0
    available=[r for r in range(M) if K+r not in lost]
    reads=set();parity=set();span=K//groups
    for r in range(groups):
        if r not in available:continue
        affected=[i for i in missing if a[r,i]]
        if len(affected)!=1:continue
        i=affected[0];v=p[r].copy();parity.add(r)
        for j in np.flatnonzero(a[r]):
            if j!=i:v^=out[j];reads.add(j)
        out[i]=v;missing.remove(i)
    if not missing:return out,len(reads)+len(parity),len(parity)
    chosen=independent(a,available,missing)
    if len(chosen)!=len(missing):return None,0,0
    rhs=p[chosen].copy();parity.update(chosen)
    unavailable=set(missing)
    for rr,r in enumerate(chosen):
        for i in np.flatnonzero(a[r]):
            i=int(i)
            if i not in unavailable:
                rhs[rr]^=vmul(int(a[r,i]),out[i])
                if i not in lost:reads.add(i)
    z=inverse(a[np.ix_(chosen,missing)])
    for rr,i in enumerate(missing):
        for c in range(len(missing)):out[i]^=vmul(int(z[rr,c]),rhs[c])
    return out,len(reads)+len(parity),len(parity)
def geom(groups,lost,interleave=False):
    span=K//groups
    local=sum(any((i%groups==r if interleave else r*span<=i<(r+1)*span) for i in lost if i<K) and K+r not in lost for r in range(groups))
    global_available=sum(K+r not in lost for r in range(groups,M))
    return sum(i<K for i in lost)<=local+global_available
def run(raw):
    d=np.frombuffer(raw,dtype='<u2').astype(np.uint16).reshape(K,PAGE//2)
    print('corpus',hashlib.sha256(raw).hexdigest(),flush=True)
    for g in [8,16,32]:
        a=matrix(g,True);start=time.perf_counter_ns();p=encode(a,d)
        print('encode',g,'bytes',p.nbytes,'ns',time.perf_counter_ns()-start,flush=True)
        tests=[('single',{17}),('local_parity_and_data',{17,K+17%g}),('burst32',set(range(17,49))),('dispersed16',set(random.Random(43).sample(range(K),16))),('mixed24',set(random.Random(78).sample(range(K+M),24))),('mixed32',set(random.Random(79).sample(range(K+M),32))),('allparity',set(range(K,K+M))),('concentrated',set(range(0,32)))]
        for name,lost in tests:
            t=time.perf_counter_ns();r,reads,parity=decode(a,g,d,p,lost)
            assert r is None or r.astype('<u2').tobytes()==raw
            assert r is None or geom(g,lost,True)
            print('actual',g,name,'exact',r is not None,'structural_possible',geom(g,lost,True),'read_blocks',reads,'parity_reads',parity,'ns',time.perf_counter_ns()-t,flush=True)
        for n in [8,16,24,32,33]:
            rng=random.Random(1000+n);samples=[set(rng.sample(range(K+M),n))for _ in range(200)]
            possible=[x for x in samples if geom(g,x,True)]
            passed=sum(len(independent(a,[r for r in range(M) if K+r not in x],sorted(i for i in x if i<K)))==sum(i<K for i in x) for x in possible)
            print('rank_sample',g,n,'possible',len(possible),'rank_pass',passed,'total',len(samples),flush=True)
if __name__=='__main__':
    for p in sys.argv[1:]:run(Path(p).read_bytes()[:K*PAGE])
