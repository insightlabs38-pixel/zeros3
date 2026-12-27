"""Two adjacent native-sized stripe groups sharing two heavy parities.
Exact actual-byte research; comparator GF16 Cauchy with original native 16+2 geometry,
not the actual native GF256 file format.
"""
import hashlib, itertools, json, random, sys,time
from pathlib import Path
import numpy as np
import mr_h2 as mr
from field_reference import PAGE,K,vmul,inv,inverse
# Use the same tested construction at a smaller domain.
mr.K=32
H,G,groups,loc=mr.matrix(2,'contiguous')
assert [len(x) for x in groups]==[18,18] and G.shape==(4,32)
baseline=np.array([[inv(i^(16+j)) for i in range(16)] for j in range(2)],np.uint16)

def physical(pair,idx):
    # Exactly the native K16 columns ×16 rows of 4KiB pages. Parity columns
    # appended after all data columns. Global/local positions each tied to one row.
    if idx<32:
        row=pair*2+idx//16;col=idx%16
        return col*16+row
    j=idx-32;row=pair*2+j%2;col=j//2
    return 256+col*16+row

MAPPING=[[physical(p,i) for i in range(36)] for p in range(8)]
assert sorted(sum(MAPPING,[]))==list(range(288))
def original_code(data):
    out=np.zeros((288,PAGE//2),np.uint16);out[:256]=data
    for row in range(16):
        for j in range(2):
            for i in range(16):out[256+j*16+row]^=vmul(int(baseline[j,i]),data[i*16+row])
    return out
def pair_code(data):
    out=np.zeros((288,PAGE//2),np.uint16);out[:256]=data
    for mapping in MAPPING:
        x=mr.encode(G,data[mapping[:32]])
        out[mapping[32:]]=x[32:]
    return out
def stock_feasible(loss):
    byrow=[0]*16
    for c in loss:byrow[c%16]+=1
    return max(byrow)<=2
def pair_feasible(loss):
    for mapping in MAPPING:
        e={i for i,c in enumerate(mapping) if c in loss}
        if not mr.feasible(e,loc,2):return False
    return True

def stock_repair(code,loss):
    if not stock_feasible(loss):return None,0
    out=code.copy();out[list(loss)]=0;reads=set()
    for row in range(16):
        d=[i for i in range(16) if i*16+row in loss]
        p=[j for j in range(2) if 256+j*16+row not in loss]
        if d:
            chosen=p[:len(d)];rhs=out[[256+j*16+row for j in chosen]].copy()
            reads.update(256+j*16+row for j in chosen)
            for j,k in enumerate(chosen):
                for i in range(16):
                    if i not in d:
                        c=i*16+row;rhs[j]^=vmul(int(baseline[k,i]),out[c]);reads.add(c)
            z=inverse(baseline[np.ix_(chosen,d)])
            for j,i in enumerate(d):
                for m in range(len(d)):out[i*16+row]^=vmul(int(z[j,m]),rhs[m])
        for j in range(2):
            c=256+j*16+row
            if c in loss:
                for i in range(16):
                    k=i*16+row;out[c]^=vmul(int(baseline[j,i]),out[k])
                    if k not in loss:reads.add(k)
    return out,len(reads)

def pair_repair(code,loss):
    if not pair_feasible(loss):return None,0
    out=code.copy();reads=0
    for mapping in MAPPING:
        e={i for i,c in enumerate(mapping) if c in loss}
        if not e:continue
        x,r=mr.repair(H,groups,code[mapping],e);assert x is not None
        out[mapping]=x;reads+=r
    return out,reads

def run(data):
    raw=data[:K*PAGE];d=np.frombuffer(raw,dtype='<u2').reshape(K,PAGE//2)
    codes={}
    for name,enc in [('stock',original_code),('paired',pair_code)]:
        t=time.perf_counter_ns();codes[name]=enc(d);elapsed=time.perf_counter_ns()-t
        print(json.dumps(dict(event='encode',code=name,sha=hashlib.sha256(raw).hexdigest(),parity_bytes=codes[name][K:].nbytes,parity_sha=hashlib.sha256(codes[name][K:].astype('<u2').tobytes()).hexdigest(),ns=elapsed)),flush=True)
    tests={'single-data':{17},'single-parity':{256},'same-row-2':{0,16},'same-row-3':{0,16,32},'three-plus-one':{0,16,32,1},'two-plus-two':{0,16,1,17},'same-row-4':{0,16,32,48},'one-physical-column':set(range(0,16)),'two-physical-columns':set(range(32)),'whole-parity':set(range(256,288)),'contiguous-burst32':set(range(17,49)),'random16':set(random.Random(18).sample(range(288),16)),'random32':set(random.Random(17).sample(range(288),32))}
    for case,loss in tests.items():
        for name,repair,feas in [('stock',stock_repair,stock_feasible),('paired',pair_repair,pair_feasible)]:
            t=time.perf_counter_ns();got,reads=repair(codes[name],loss);elapsed=time.perf_counter_ns()-t
            exact=got is not None;assert exact==feas(loss)
            if exact:assert np.array_equal(got,codes[name])
            print(json.dumps(dict(event='actual',case=case,code=name,loss=len(loss),exact=exact,reads=reads,ns=elapsed)),flush=True)

def geometry():
    # Independent exhaustive verification on one superstripe's 66,712 subsets up to four erasures.
    count={}
    for n in range(1,5):
        native=pair=better=0
        for lost in itertools.combinations(range(36),n):
            phys={MAPPING[0][i] for i in lost}
            a=stock_feasible(phys);b=pair_feasible(phys)
            assert not a or b
            native+=a;pair+=b;better+=b and not a
        count[n]=[native,pair,better]
    print(json.dumps(dict(event='exhaustive',counts=count)),flush=True)
    for size in (3,4,5,6,8,12,16,24,32):
        rng=random.Random(2135+size);stock=paired=0
        for _ in range(4000):
            loss=set(rng.sample(range(288),size))
            a=stock_feasible(loss);b=pair_feasible(loss);assert not a or b
            stock+=a;paired+=b
        print(json.dumps(dict(event='random-mixed',loss=size,stock=stock,paired=paired,trials=4000)),flush=True)
    for size in (16,24,32,33,48):
        native=pair=0
        for start in range(256-size+1):
            loss=set(range(start,start+size));a=stock_feasible(loss);b=pair_feasible(loss);assert not a or b
            native+=a;pair+=b
        print(json.dumps(dict(event='all-bursts',loss=size,stock=native,paired=pair,trials=256-size+1)),flush=True)
    # Explicit domain correlation: three columns with affected one-row subranges.
    for cols in ((0,1,2),(0,7,15)):
        for rows in ((0,), (0,1),(0,3),(0,2,4,6)):
            loss={c*16+r for c in cols for r in rows}
            print(json.dumps(dict(event='domain',columns=cols,rows=rows,stock=stock_feasible(loss),paired=pair_feasible(loss))),flush=True)
if __name__=='__main__':
    geometry()
    for p in sys.argv[1:]:run(Path(p).read_bytes())
