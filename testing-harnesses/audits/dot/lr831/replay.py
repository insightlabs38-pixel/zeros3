#!/usr/bin/env python3
"""Exact model of DF93 per-manifest hit storage; no timings or wire changes."""
import json,random
def df93(hits,roots,own,q):
    pairs=set()
    for i,label in roots:
        a=hits(i)
        if a is None:continue
        pairs.update((x,label)for x in a)
    count=[0]*q;elsewhere=[False]*q
    for x,label in pairs:
        count[x]+=1
        if label!=own:elsewhere[x]=True
    return count,elsewhere,len(pairs)
def model(n,q,prob,advanced,seed):
    rng=random.Random(seed)
    code=[0]*n
    spill=[]
    stock=[]
    roots=[]
    for i in range(n):
        if i%511==0:
            h=None
        elif rng.random()<prob:
            # Normalize the same repeated q positions DF93's sort/compact would.
            k=1 if rng.random()<advanced else rng.randrange(2,9)
            h=tuple(sorted(set(rng.randrange(q)for _ in range(k))))
        else:
            h=()
        stock.append(h)
        if h:
            if len(h)==1:code[i]=h[0]+1
            else:spill.append(h);code[i]=-len(spill)
        for j in range(1+(i%37==0)+(i%137==0)):
            # Distinct manifests can expand to multiple equal root labels.
            roots.append((i,f"v:{j}:{i%max(1,n-7)}"))
    def unpack(i):
        c=code[i]
        if c>0:return (c-1,)
        if c<0:return spill[-c-1]
        return ()
    before=df93(stock.__getitem__,roots,"v:0:1",q)
    after=df93(unpack,roots,"v:0:1",q)
    assert before==after
    stock_bytes=25*n+4*sum(len(h)for h in stock if h)
    tagged_bytes=4*n+24*len(spill)+4*sum(map(len,spill))
    return dict(n=n,q=q,positive=sum(bool(h)for h in stock),multis=len(spill),
        distinct_pairs=before[-1],stock_lower_bound=stock_bytes,tagged_lower_bound=tagged_bytes,
        body_ratio=tagged_bytes/stock_bytes,exact=True)
print(json.dumps([model(n,q,p,a,k) for k,(n,q,p,a) in enumerate([
 (20000,8,.005,.95),(20000,64,.05,.8),(20000,64,.5,.8),
 (20000,64,.95,.2),(100000,64,.2,.60),(100000,8,.005,.95)])],indent=2))
