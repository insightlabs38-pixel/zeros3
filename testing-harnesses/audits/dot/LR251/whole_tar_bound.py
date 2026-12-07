#!/usr/bin/env python3
"""Freeze LR250's strongest simple cell, and apply it to complete tar bytes."""
import bisect
import collections
import json
from pathlib import Path
import random
import sys
from type_conditioned import CLASSES,K,category,training,load,trained,compress,expand,p95,varlen,cfree,dfree,cc,dd

W=4*K
def whole(out, old_path, target_path, label):
    old,_,_,om = load(old_path)
    plain,_,starts,nm = load(target_path)
    vals=training(old,om)
    pool={k:trained(v,1024) for k,v in vals.items()}
    charge={}
    for k,d in pool.items():
        a=compress(d); assert expand(a,len(d))==d
        charge[k]=len(a)+8+17
    def find(lo,hi):
        i=max(0,bisect.bisect_right(starts,lo)-1)
        counts=collections.Counter()
        for name,(a,b) in nm[i:]:
            if a>=hi:break
            k=category(name)
            if k in pool and b>lo:counts[k]+=min(b,hi)-max(a,lo)
        if counts:
            k,n=counts.most_common(1)[0]
            if 5*n>=3*(hi-lo):return k
        return None
    parts=[plain[i:i+W]for i in range(0,len(plain),W)]
    base=[compress(p)for p in parts]
    best={}
    savings=collections.Counter()
    for i,p in enumerate(parts):
        k=find(i*W,i*W+len(p))
        if k is None:continue
        q=compress(p,pool[k])
        tag=varlen(i+1)+2
        assert expand(q,len(p),pool[k])==p
        diff=len(base[i])-len(q)-tag
        if diff>0 and (8+len(q)+tag+charge[k]+17)<=1.5*(8+len(base[i])):
            best[i]=(k,q,tag)
            savings[k]+=diff
    accepted={k for k,v in savings.items() if v>charge[k]}
    if sum(savings[k]-charge[k]for k in accepted)<=17: accepted=set()
    rec=[best[i] if i in best and best[i][0] in accepted else (None,p,0) for i,p in enumerate(base)]
    independent=17+sum(8+len(p)for p in base)
    retained=17+sum(8+len(p)+t for _,p,t in rec)+sum(charge[k]for k in accepted)+(17 if accepted else 0)
    assert retained<=independent
    base_read,cold=[],[]
    r=random.Random(251)
    for _ in range(1024):
        at=r.randrange(0,len(plain)-4096+1)
        lo,hi=at//W,(at+4095)//W+1
        data=b''.join(expand(p,len(parts[i]),pool[k] if k else b"") for i,(k,p,_)in enumerate(rec[lo:hi],lo))
        assert data[at-lo*W:at-lo*W+4096]==plain[at:at+4096]
        docs={k for k,_,_ in rec[lo:hi]if k}
        b=sum(8+len(p) for p in base[lo:hi])
        c=sum(8+len(p)+t for _,p,t in rec[lo:hi])+sum(charge[k]for k in docs)+(17 if docs else 0)
        assert c<=1.5*b
        base_read.append(b);cold.append(c)
    (out/f'{label}.tar').write_bytes(plain)
    print(json.dumps(dict(family=label,plaintext_B=len(plain),independent_B=independent,retained_B=retained,
                          p95_independent=p95(base_read),p95_cold=p95(cold),exact=len(cold),used=sorted(accepted))))

if __name__=='__main__':
    try:
        out=Path(sys.argv[1]);out.mkdir(exist_ok=True)
        for a,b,l in zip(sys.argv[2::3],sys.argv[3::3],sys.argv[4::3]):whole(out,a,b,l)
    finally:
        cfree(cc);dfree(dd)
