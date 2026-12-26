"""Independent block-erasure reference, no native format or default.
Actual global Cauchy GF(2^16) parity and decoding on 1 MiB source-derived data.
Current column geometry modeled exactly at 16+2, slice=16 KiB, no metadata losses.
"""
import argparse, hashlib, itertools, json, random, time
from pathlib import Path
import numpy as np
PAGE=4096;K=256;M=32;SLICE=4
N=1<<16
EXP=np.zeros(2*(N-1), dtype=np.uint16)
LOG=np.zeros(N,dtype=np.int32)
x=1
for i in range(N-1):
    if x==0 or i and x==1:raise AssertionError("primitive cycle")
    EXP[i]=x;LOG[x]=i
    x <<= 1
    if x&N:x ^= 0x1100b
assert x==1 and len(set(map(int,EXP[:N-1])))==N-1
EXP[N-1:]=EXP[:N-1]
def mul(a,b):
    return int(EXP[LOG[a]+LOG[b]]) if a and b else 0
def inv(a):
    if a==0:raise ValueError("zero inverse")
    return int(EXP[N-1-int(LOG[a])])
def vmul(a,b):
    if a==0:return np.zeros_like(b)
    if a==1:return b
    r=EXP[LOG[a]+LOG[b]]
    r[b==0]=0
    return r
COEF=np.array([[inv(i^(K+j)) for i in range(K)]for j in range(M)],dtype=np.uint16)
def encode(d):
    out=np.zeros((M,PAGE//2), dtype=np.uint16)
    for j in range(M):
        for i in range(K):out[j]^=vmul(int(COEF[j,i]),d[i])
    return out
def inverse(a):
    a=np.array(a,dtype=np.uint16,copy=True);n=len(a);z=np.eye(n,dtype=np.uint16)
    for c in range(n):
        p=next((i for i in range(c,n) if a[i,c]),None)
        if p is None:raise ValueError("singular")
        if p!=c:a[[p,c]]=a[[c,p]];z[[p,c]]=z[[c,p]]
        f=inv(int(a[c,c]));a[c]=vmul(f,a[c]);z[c]=vmul(f,z[c])
        for i in range(n):
            if i!=c and a[i,c]:
                f=int(a[i,c]);a[i]^=vmul(f,a[c]);z[i]^=vmul(f,z[c])
    assert np.array_equal(a,np.eye(n,dtype=np.uint16))
    return z
def recover(d,p,lost):
    # Known erasure positions; each retained block has an independent trusted digest in a real format.
    missing=sorted(x for x in lost if x<K)
    parity=[j for j in range(M) if K+j not in lost]
    if len(missing)>len(parity):return None
    out=d.copy()
    if not missing:return out
    out[missing]=0
    used=parity[:len(missing)]
    rhs=p[used].copy()
    available=np.ones(K,dtype=bool);available[missing]=False
    for row,j in enumerate(used):
        for i in np.flatnonzero(available):rhs[row]^=vmul(int(COEF[j,i]),out[i])
    z=inverse(COEF[np.ix_(used,missing)])
    for row,i in enumerate(missing):
        for j in range(len(missing)):out[i]^=vmul(int(z[row,j]),rhs[j])
    return out
def column_success(missing,slice_pages):
    # 16 data columns, each 16 pages, and two equal-size parity columns.
    # Any changed page refuses its complete authenticated slice.
    groups={}
    for b in missing:
        col,row=divmod(b,16)
        groups.setdefault(row//slice_pages,set()).add(col)
    return all(len(x)<=2 for x in groups.values())
def sample(seed,k,n=K+M):
    return set(random.Random(seed).sample(range(n),k))
def run(data):
    assert len(data)==K*PAGE
    d=np.frombuffer(data,dtype="<u2").astype(np.uint16).reshape(K,PAGE//2)
    t=time.perf_counter_ns();p=encode(d);print("global_encode_ns",time.perf_counter_ns()-t,"data",len(data),"parity",p.nbytes,"sha",hashlib.sha256(data).hexdigest())
    for name,missing in [
        ("none",set()),("one",{0}),("burst-32",set(range(17,49))),
        ("data-32",sample(902,32,K)),("mixed-32",sample(122,32)),
        ("parity-32",set(range(K,K+M))),("overbudget",sample(228,33)),
        ("holdout-32",sample(2047,32)),
    ]:
        start=time.perf_counter_ns();r=recover(d,p,missing);elapsed=time.perf_counter_ns()-start
        assert (r is not None)==(len(missing)<=M)
        if r is not None:assert r.astype("<u2").tobytes()==data
        print("actual",name,"erasures",len(missing),"data_missing",sum(x<K for x in missing),"exact",r is not None,"decode_ns",elapsed,"column16k",column_success(missing,4),"column4k",column_success(missing,1))
    # Geometry characterization, not 2000 actual decodes. Both schemes have exactly 128 KiB parity.
    for count in (1,2,4,8,16,24,32,33,48):
        a=[sample(1000*i+count,count)for i in range(2000)]
        c=[set(range(i,i+count))for i in range(K+M-count+1)]
        print("geometry",count,"random16k",sum(column_success(x,4)for x in a),"/",len(a),"random4k",sum(column_success(x,1)for x in a),"/",len(a),"burst16k",sum(column_success(x,4)for x in c),"/",len(c),"burst4k",sum(column_success(x,1)for x in c),"/",len(c),"global_mds_bound",count<=M)
    print("digest_metadata_lower_bound_bytes", "global",2*(K+M)*32,"column16k",2*18*4*32,"column4k",2*18*16*32)
def main():
    p=argparse.ArgumentParser();p.add_argument("source");p.add_argument("holdout");a=p.parse_args()
    run(Path(a.source).read_bytes()[:K*PAGE]);run(Path(a.holdout).read_bytes()[:K*PAGE])
if __name__=="__main__":main()
