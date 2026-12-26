"""Reference Cauchy local groups: weighted split and uniform local repair.
No format; actual reconstruction of data and all missing parity on real bodies.
"""
import sys,time,hashlib,random
from pathlib import Path
import numpy as np
from field_reference import K,M,PAGE,COEF,vmul,inv,inverse
def rank_select(a,rows,missing):
    chosen=[];basis={}
    for r in rows:
        v=a[r,missing].copy()
        for c,b in sorted(basis.items()):
            if v[c]:v^=vmul(int(v[c]),b)
        nz=np.flatnonzero(v)
        if len(nz):
            c=int(nz[0]);basis[c]=vmul(inv(int(v[c])),v);chosen.append(r)
        if len(chosen)==len(missing):break
    return chosen
def build(p,mode):
    r=M-p
    a=np.zeros((M,K),dtype=np.uint16);a[:r]=COEF[:r]
    domain=K+r if mode=='uniform' else K
    segments=np.array_split(np.arange(domain),p)
    groups=[]
    for j,seg in enumerate(segments):
        rules={}
        for c in seg:
            c=int(c)
            if c<K:
                coef=int(COEF[r,c]) if mode!='xor' else 1
                a[r+j,c]^=coef;rules[c]=coef
            else:
                a[r+j]^=a[c-K];rules[c]=1
        rules[K+r+j]=1
        groups.append(rules)
    return a,groups
def parity(a,d):
    out=np.zeros((M,PAGE//2),dtype=np.uint16)
    for j,r in enumerate(a):
        for i in np.flatnonzero(r):out[j]^=vmul(int(r[i]),d[i])
    return out
def repair(a,groups,d,p,lost):
    raw=np.concatenate([d,p]);all=raw.copy();all[sorted(lost)]=0;missing=set(lost)
    reads=set()
    for g in groups:
        m=missing.intersection(g)
        if len(m)!=1:continue
        i=m.pop();v=np.zeros(PAGE//2,dtype=np.uint16)
        for j,c in g.items():
            if j==i:continue
            if j not in lost:reads.add(j)
            v^=vmul(c,all[j])
        all[i]=vmul(inv(g[i]),v);missing.remove(i)
    m=sorted(i for i in missing if i<K)
    if m:
        rows=rank_select(a,[j for j in range(M) if K+j not in missing],m)
        if len(rows)!=len(m):return None,0
        rhs=all[[K+j for j in rows]].copy()
        for rr,j in enumerate(rows):
            if K+j not in lost:reads.add(K+j)
            for i in np.flatnonzero(a[j]):
                i=int(i)
                if i not in missing:
                    rhs[rr]^=vmul(int(a[j,i]),all[i])
                    if i not in lost:reads.add(i)
        z=inverse(a[np.ix_(rows,m)])
        for i,c in enumerate(m):
            for j in range(len(m)):all[c]^=vmul(int(z[i,j]),rhs[j])
            missing.remove(c)
    for c in sorted(missing):
        j=c-K
        for i in np.flatnonzero(a[j]):
            i=int(i);all[c]^=vmul(int(a[j,i]),all[i])
            if i not in lost:reads.add(i)
    assert np.array_equal(all,raw)
    return all,len(reads)
def rank_ok(a,lost):
    missing=sorted(i for i in lost if i<K)
    return not missing or len(rank_select(a,[j for j in range(M) if K+j not in lost],missing))==len(missing)
def run(raw):
    d=np.frombuffer(raw,dtype='<u2').astype(np.uint16).reshape(K,PAGE//2)
    print('corpus',hashlib.sha256(raw).hexdigest(),flush=True)
    for local in [8,16]:
        globaln=M-local
        for mode in ['xor','weighted','uniform']:
            a,groups=build(local,mode)
            t=time.perf_counter_ns();p=parity(a,d);print('encode',local,mode,p.nbytes,time.perf_counter_ns()-t,flush=True)
            tests=[('single_data',{17}),('single_global',{K}),('single_local',{K+globaln}),('two_same_group',{17,18}),('burst32',set(range(17,49))),('random32',set(random.Random(79).sample(range(K+M),32))),('all_parity',set(range(K,K+M)))]
            for name,lost in tests:
                t=time.perf_counter_ns();out,reads=repair(a,groups,d,p,lost)
                print('actual',local,mode,name,'exact',out is not None,'read_blocks',reads,'ns',time.perf_counter_ns()-t,flush=True)
                assert (out is not None)==rank_ok(a,lost)
            for count in [globaln+1,32]:
                rng=random.Random(1500+count)
                x=[set(rng.sample(range(K+M),count)) for _ in range(200)]
                exact=sum(rank_ok(a,lost) for lost in x)
                print('rank',local,mode,count,exact,'/',len(x),flush=True)
                if mode=='weighted' and count==globaln+1:assert exact==len(x)
if __name__=='__main__':
    for f in sys.argv[1:]:run(Path(f).read_bytes()[:K*PAGE])
