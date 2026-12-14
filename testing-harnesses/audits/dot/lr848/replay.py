#!/usr/bin/env python3
"""Exact predecessor routing over modeled DF94 first-page keys."""
import bisect
import json
import random
import statistics
import tarfile
from pathlib import Path

def shared(a,b):
    i=0
    for x,y in zip(a,b):
        if x!=y:
            break
        i+=1
    return i

def vint(n):
    return max(1,(n.bit_length()+6)//7)

def keys_for(path,tenants):
    with tarfile.open(path,"r:*") as f:
        names=sorted({m.name.encode("utf8","surrogateescape") for m in f if m.isfile()})
    first=[];last=b"";body=rows=0
    for t in range(tenants):
        p=f"tenant-{t:04}:::".encode()+b"\0"
        for name in names:
            k=p+name
            if rows==0:
                first.append(k)
            pr=shared(last,k) if rows%16 else 0
            r=len(k)-pr
            body+=vint(pr)+vint(r)+vint(88)+r+88
            rows+=1;last=k
            if body>=16384:
                body=rows=0
    return first,names

def binary(a,key,l,r):
    work=0
    while l<r:
        m=(l+r)//2
        if a[m]<=key:
            l=m+1
        else:
            r=m
        work+=1
    return max(0,l-1),work

def profile(fences,query):
    a=fences
    n=len(a)
    P=a[0][:shared(a[0],a[-1])]
    radix=lambda k: k[len(P)] if len(k)>len(P) else 0
    code=lambda k: int.from_bytes(k[len(P):len(P)+8].ljust(8,b"\0"),"big")
    lo,hi=code(a[0]),code(a[-1])
    counts=sorted(radix(k) for k in a)
    starts=[bisect.bisect_left(counts,v) for v in range(257)]
    def expect(c):
        if hi==lo:
            return 0
        return min(n-1,max(0,(c-lo)*(n-1)//(hi-lo)))
    err=max(abs(i-expect(code(k))) for i,k in enumerate(a))+2 if hi>lo else n
    arms={k:[] for k in ("stock","one_pivot","bounded","radix")}
    admitted=0
    for k in query:
        want=max(0,bisect.bisect_right(a,k)-1)
        ans,t=binary(a,k,0,n)
        assert ans==want
        arms["stock"].append(t)
        if k.startswith(P) and hi>lo:
            i=expect(code(k))
            if a[i]<=k:
                got,t=binary(a,k,i+1,n)
            else:
                got,t=binary(a,k,0,i)
            assert got==want,(k,want,got)
            arms["one_pivot"].append(t+1)
            if 4*(2*err+1)<n:
                j,z=expect(code(k)),err
                got,t=binary(a,k,max(0,j-z),min(n,j+z+1))
                assert got==want,(k,want,got,"bounded",j,z)
                arms["bounded"].append(t)
                admitted+=1
            else:
                arms["bounded"].append(arms["stock"][-1])
        else:
            arms["one_pivot"].append(t)
            arms["bounded"].append(t)
        if k.startswith(P):
            b=radix(k)
            got,t=binary(a,k,starts[b],starts[b+1])
            assert got==want,(k,want,got,"radix")
            arms["radix"].append(t)
        else:
            arms["radix"].append(arms["stock"][-1])
    return {"fences":n,"common_prefix":len(P),"bounded_max_error_margin":err,"bounded_admissions":admitted,
            "exact_queries":len(query)*len(arms),"radix_payload_bytes":257*4,
            "arms":{k:{"mean":statistics.fmean(v),"median":statistics.median(v),
                       "p95":sorted(v)[len(v)*95//100],"max":max(v)} for k,v in arms.items()}}

def queries(fences,names,tenants,seed):
    r=random.Random(seed)
    out=[b"",b"\0",b"\xff"*80,b"tenant-0000:::",b"tenant-9999:::\0"]
    for j in range(4608):
        k=r.choice(fences) if j%3==0 else (f"tenant-{r.randrange(tenants):04}:::".encode()+b"\0"+r.choice(names))
        out.append(k if j%4<2 else k+b"<miss>" if j%4==2 else k[:r.randrange(len(k)+1)])
    return out

if __name__=="__main__":
    results=[]
    for file in sorted(Path("lr735/fixture").glob("*.tar.gz")):
        for t in (1,12):
            a,names=keys_for(file,t)
            results.append({"lane":file.name,"tenants":t,**profile(a,queries(a,names,t,848))})
    rng=random.Random(1848)
    nums=[i*128 for i in range(4096)]
    for lane,v in [("uniform-u64",nums),("piecewise-u64",[i*i+i for i in range(4096)])]:
        a=[b"u\0"+x.to_bytes(8,"big") for x in v]
        q=[b"u\0"+min((1<<64)-1,rng.randrange(v[-1]+128)).to_bytes(8,"big") for _ in range(4608)]
        q+=[a[0],a[-1],b"",b"zzz",b"u\0\x00"]
        results.append({"lane":lane,"tenants":1,**profile(a,q)})
    print(json.dumps({"lanes":results,"independent_oracle":"bisect_right minus one, clipped to page zero"},indent=2))
