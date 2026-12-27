"""Exact two-global MR proof/experiment. Independent research, no native format."""
import hashlib, itertools, json, random, time, sys
from pathlib import Path
import numpy as np
from field_reference import K, M, PAGE, EXP, LOG, mul, inv, inverse, vmul

def matrix(groups,layout):
    # Data positions followed by two global parity positions and each locality parity.
    assert 1<=groups<=M-2
    assignments=[[] for _ in range(groups)]
    if layout=='interleaved':
        for i in range(K):assignments[i%groups].append(i)
    else:
        for j,seg in enumerate(np.array_split(np.arange(K),groups)):
            assignments[j].extend(map(int,seg))
    assignments[0].append(K)
    assignments[min(1,groups-1)].append(K+1)
    for j,g in enumerate(assignments):g.append(K+2+j)
    h=np.zeros((groups+2,K+groups+2),dtype=np.uint16)
    loc={}
    slopes=[]
    # Multiplicative subgroup order 255, generator^257, disjoint cosets lambda_i=generator^i.
    # Scale each column of Lemma 4.2(a=1) by alpha^-1: local coefficient 1,
    # global coordinates lambda/alpha and alpha. Shortening unused data permits ragged groups.
    for j,g in enumerate(assignments):
        alpha=[int(EXP[i*257]) for i in range(len(g))]
        lam=int(EXP[j])
        assert len(g)<=255
        for c,x in zip(g,alpha):
            h[j,c]=1; h[groups,c]=mul(lam,inv(x)); h[groups+1,c]=x;loc[c]=j
        # For any pair the reduced global-vector slope is alpha_i*alpha_j/lambda.
        # Every slope lies in exactly this group's distinct coset.
        sl=set()
        for u,v in itertools.combinations(g,2):
            a=int(h[groups,u]^h[groups,v]);b=int(h[groups+1,u]^h[groups+1,v])
            assert a and b
            sl.add(mul(b,inv(a)))
        assert all(int(LOG[v])%257==(-j)%257 for v in sl)
        assert all(not sl&other for other in slopes)
        slopes.append(sl)
        # Any three erased coordinates in one group give a nonsingular 3x3 restriction.
        for cols in itertools.combinations(g,3):
            inverse(h[np.ix_([j,groups,groups+1],cols)])
    assert len(loc)==h.shape[1]
    z=inverse(h[:,K:])
    gen=np.zeros((groups+2,K),np.uint16)
    for i in range(groups+2):
        for j in range(groups+2):
            if z[i,j]:gen[i]^=vmul(int(z[i,j]),h[j,:K])
    return h,gen,assignments,loc

def encode(gen,d):
    out=np.zeros((len(gen),len(d[0])),np.uint16)
    for i,row in enumerate(gen):
        for j in np.flatnonzero(row):
            out[i]^=vmul(int(row[j]),d[j])
    return np.concatenate([d,out])

def rank_rows(h,cols):
    chosen=[];basis={}
    for i,row in enumerate(h[:,cols]):
        r=row.copy()
        for k,b in sorted(basis.items()):
            if r[k]:r^=vmul(int(r[k]),b)
        nz=np.flatnonzero(r)
        if len(nz):
            k=int(nz[0]);basis[k]=vmul(inv(int(r[k])),r);chosen.append(i)
        if len(chosen)==len(cols):break
    return chosen

def feasible(lost,loc,ng):
    counts=[0]*ng
    for i in lost:counts[loc[i]]+=1
    return sum(max(0,n-1) for n in counts)<=2

def repair(h,groups,code,lost):
    original=set(lost); missing=set(lost)
    out=code.copy();out[list(missing)]=0;reads=set()
    # Resolve singleton locality without global reads, even if a heavy parity is lost.
    for g in groups:
        misses=missing.intersection(g)
        if len(misses)==1:
            k=next(iter(misses))
            for i in g:
                if i!=k:out[k]^=out[i];reads.add(i)
            missing.remove(k)
    if missing:
        cols=sorted(missing);rows=rank_rows(h,cols)
        if len(rows)!=len(cols):return None,0
        r=np.zeros((len(rows),out.shape[1]),np.uint16)
        for j,i in enumerate(rows):
            for c in np.flatnonzero(h[i]):
                if c not in missing:
                    r[j]^=vmul(int(h[i,c]),out[c])
                    if c not in original:reads.add(int(c))
        z=inverse(h[np.ix_(rows,cols)])
        for i,c in enumerate(cols):
            for j in range(len(cols)):out[c]^=vmul(int(z[i,j]),r[j])
    return out,len(reads)

def run(raw,h,gen,groups,loc,layout):
    ng=len(groups);d=np.frombuffer(raw,dtype='<u2').reshape(K,PAGE//2)
    t=time.perf_counter_ns();code=encode(gen,d);enc=time.perf_counter_ns()-t
    print(json.dumps(dict(event='encode',layout=layout,groups=ng,data_sha=hashlib.sha256(raw).hexdigest(),parity_sha=hashlib.sha256(code[K:].astype('<u2').tobytes()).hexdigest(),parity_bytes=code[K:].nbytes,ns=enc)),flush=True)
    rng=random.Random(2134)
    one_each={g[0] for g in groups}
    max_pattern=one_each|{groups[0][1],groups[1][1]}
    triple_pattern=one_each|{groups[0][1],groups[0][2]}
    impossible=one_each|{groups[0][1],groups[1][1],groups[2][1]}
    tests={'single_data':{17},'single_global':{K},'single_local':{K+2},'same_group_pair':set(groups[0][:2]),'one_each':one_each,'max_two_groups':max_pattern,'max_triple':triple_pattern,'over_topology':impossible,'all_parity':set(range(K,len(code))),'burst32':set(range(17,49)) if len(code)>49 else set(),'random32':set(rng.sample(range(len(code)),32))}
    for name,loss in tests.items():
        expect=feasible(loss,loc,ng);start=time.perf_counter_ns();got,reads=repair(h,groups,code,loss);ns=time.perf_counter_ns()-start
        assert expect==(got is not None),(layout,ng,name,expect)
        if got is not None:assert np.array_equal(code,got)
        print(json.dumps(dict(event='actual',layout=layout,groups=ng,case=name,loss=len(loss),exact=expect,reads=reads,ns=ns)),flush=True)

def main():
    paths=[Path(x) for x in sys.argv[1:]]
    results=[]
    for g in (8,16,30):
        for layout in ('contiguous','interleaved'):
            start=time.perf_counter_ns();h,gen,groups,loc=matrix(g,layout)
            parity=g+2
            cnt={}
            rng=random.Random(2134+g)
            # Compare the explicit MR topology predicate to an independent matrix rank calculation.
            for size in (1,3,parity,parity+1):
                trials=200;ok=0
                for _ in range(trials):
                    lost=set(rng.sample(range(h.shape[1]),size));feas=feasible(lost,loc,g)
                    actual=len(rank_rows(h,sorted(lost)))==len(lost)
                    assert feas==actual,(g,layout,size,lost)
                    ok+=actual
                cnt[size]=ok
            print(json.dumps(dict(event='coefficient-proof',groups=g,layout=layout,parity=parity,group_sizes=list(map(len,groups)),all_triples_nonzero=True,all_distinct_group_slope_cosets=True,random_rank=cnt,ns=time.perf_counter_ns()-start)),flush=True)
            for p in paths:
                raw=p.read_bytes()[:K*PAGE];assert len(raw)==K*PAGE
                run(raw,h,gen,groups,loc,layout)

if __name__=='__main__':main()
