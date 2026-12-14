#!/usr/bin/env python3
"""Exact static snapshot-index rank oracle for global and per-block head compression."""
import argparse, hashlib, json, tarfile
from bisect import bisect_left
from pathlib import Path
from random import Random

def lcp(a,b):
    n=0
    while n<min(len(a),len(b)) and a[n]==b[n]:
        n+=1
    return a[:n]

def before(prefix,tail,q):
    qh=q[:len(prefix)]
    if qh!=prefix:
        return prefix<qh
    return tail<q[len(prefix):]

class Blocks:
    def __init__(self,keys,width):
        self.width=width
        self.groups=[]
        self.prefix_bytes=0
        self.suffix_bytes=0
        for i in range(0,len(keys),width):
            g=keys[i:i+width]
            p=lcp(g[0],g[-1])
            self.groups.append((p,[s[len(p):] for s in g]))
            self.prefix_bytes+=len(p)
            self.suffix_bytes+=sum(len(s)-len(p) for s in g)
        self.size=len(keys)

    def rank(self,q):
        lo,hi=0,len(self.groups)
        steps=0
        while lo<hi:
            j=(lo+hi)//2
            p,s=self.groups[j]
            steps+=1
            if before(p,s[-1],q):
                lo=j+1
            else:
                hi=j
        if lo==len(self.groups):
            return self.size,steps
        p,s=self.groups[lo]
        if q[:len(p)]!=p:
            # q above the prefix could not have reached this block.
            assert q[:len(p)]<p
            return lo*self.width,steps+1
        return lo*self.width+bisect_left(s,q[len(p):]),steps+1

def rank_baseline(rows,q):
    lo,hi=0,len(rows)
    probes=0
    while lo<hi:
        j=(lo+hi)//2
        probes+=1
        if rows[j]<q:lo=j+1
        else:hi=j
    return lo,probes

def check(keys):
    k=sorted(set(keys))
    assert k
    rng=Random(8499)
    q=[b"", b"\xff"*81, b"\x00", *k]
    q += [x+b"\x00" for x in k]
    q += [x[:rng.randrange(len(x)+1)] for x in k]
    q += [rng.randbytes(rng.randrange(1,45)) for _ in range(750)]
    oracle=[rank_baseline(k,s) for s in q]
    out={"rows":len(k),"oracle_queries":len(q),"flat_bytes":72*len(k)+sum(map(len,k))+4}
    for w in [len(k),8,32,128]:
        enc=Blocks(k,w)
        findings=[enc.rank(s) for s in q]
        assert all(i==j for (i,_),(j,_) in zip(oracle,findings)),w
        extra=8*len(enc.groups) if w!=len(k) else 0
        out[str(w) if w!=len(k) else "global"]={
         "modeled_bytes":72*len(k)+enc.prefix_bytes+enc.suffix_bytes+extra+4,
         "mean_group_probes":sum(s for _,s in findings)/len(q),
         "mean_flat_probes":sum(s for _,s in oracle)/len(q)}
    return out

def main():
    p=argparse.ArgumentParser()
    p.add_argument("files",type=Path,nargs="+")
    args=p.parse_args()
    out={}
    for f in args.files:
        with tarfile.open(f) as t:
            entries=[x.name.encode() for x in t if x.isfile()]
        out[f.name]={"input_sha256":hashlib.sha256(f.read_bytes()).hexdigest(),
            "original":check(entries),
            "split":check([str(n%47).encode()+b"/"+x.partition(b"/")[2] for n,x in enumerate(entries)])}
    random=[hashlib.sha256(str(i).encode()).digest() for i in range(4000)]
    out["mixed_prefix"]={"all":check([b"a/"*100+x for x in random]+[b"z/"+x for x in random])}
    out["empty_prefix"]={"all":check(random)}
    print(json.dumps(out,indent=2,sort_keys=True))
if __name__=="__main__":
    main()
