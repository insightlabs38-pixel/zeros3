"""Exact set reduction via bounded sorted runs versus the export hash plan."""
from random import Random
import json

def merge(a,b):
    res=[]
    i=j=work=0
    while i<len(a) and j<len(b):
        work+=1
        if a[i]<b[j]:res.append(a[i]);i+=1
        elif a[i]>b[j]:res.append(b[j]);j+=1
        else:res.append(a[i]);i+=1;j+=1
    res.extend(a[i:]);res.extend(b[j:])
    return res,work

def runs(x,blk):
    live={}
    peak=work=0
    for off in range(0,len(x),blk):
        arr=x[off:off+blk]
        v=sorted(set(arr));depth=0
        peak=max(peak,sum(map(len,live.values()))+len(v)+len(arr))
        while depth in live:
            old=live.pop(depth)
            new,w=merge(old,v)
            peak=max(peak,sum(map(len,live.values()))+len(old)+len(v)+len(new))
            v=new
            work+=w;depth+=1
        live[depth]=v
    out=[]
    for _,v in sorted(live.items()):
        old=out
        out,w=merge(out,v)
        peak=max(peak,len(old)+len(v)+len(out))
        work+=w
    return out,peak,work

def bounded_hash(x,cap):
    seen=set();out=[];probes=peak=0;active=True
    for r in x:
        if active:
            probes+=1
            if r in seen:continue
            if len(seen)==cap:
                active=False
                seen.clear()
            else:
                seen.add(r)
        out.append(r)
        peak=max(peak,len(out)+len(seen))
    return sorted(set(out)),peak,probes

out=[]
n=131072
for seed in range(6):
    r=Random(83400+seed)
    for profile in ('unique','clustered','distant-share','phase-change','moderate'):
        if profile=='unique':x=list(range(n));r.shuffle(x)
        elif profile=='clustered':x=[i//32 for i in range(n)]
        elif profile=='distant-share':x=[i%8192 for i in range(n)]
        elif profile=='phase-change':x=[i%128 if i<n//4 else i for i in range(n)]
        else:x=[r.randrange(8192) if r.random()<.80 else i+8192 for i in range(n)]
        truth=sorted(set(x))
        h,p,w=bounded_hash(x,65536)
        assert h==truth
        a,b,c=runs(x,8192)
        assert a==truth
        out.append(dict(seed=seed,profile=profile,rows=n,unique=len(truth),run_peak_rows=b,run_merges=c,hash_peak_keys_and_rows=p,hash_probes=w))
print(json.dumps(out,indent=2))
