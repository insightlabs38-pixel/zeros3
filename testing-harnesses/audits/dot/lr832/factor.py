"""Exact counting factorization model; no disk I/O or engine timings."""
from collections import defaultdict, Counter
from random import Random
import json

def tally(entries, vectors, own):
    truth=defaultdict(set)
    pairs=0
    for root, m in entries:
        truth[root].update(vectors[m])
        pairs+=len(vectors[m])
    counts=Counter(); elsewhere=set()
    for root, hits in truth.items():
        counts.update(hits)
        if root!=own: elsewhere.update(hits)
    return counts, elsewhere, pairs

def factor(entries, vectors, own):
    first={}
    picked=Counter()
    other=Counter()
    escape=defaultdict(set)
    for root,m in entries:
        hits=vectors[m]
        if not hits: continue
        if root not in first:
            first[root]=m
            picked[m]+=1
            if root!=own: other[m]+=1
        elif first[root]!=m:
            pending=escape[root]
            for j in hits:
                if j not in vectors[first[root]]: pending.add(j)
    counts=Counter(); elsewhere=set()
    work=0
    for m, n in picked.items():
        for j in vectors[m]:
            counts[j]+=n
            if other[m]: elsewhere.add(j)
            work+=1
    for root,hits in escape.items():
        counts.update(hits);work+=len(hits)
        if root!=own: elsewhere.update(hits)
    return counts, elsewhere, work, len(picked), len(escape)

out=[]
for seed in range(24):
    r=Random(83200+seed)
    for width,repeats in [(1,1),(3,2),(64,1),(64,8),(256,24)]:
        n=512
        vec=[frozenset(r.sample(range(width), r.randint(0,width))) for _ in range(n)]
        entries=[((epoch,i),i) for epoch in range(repeats) for i in range(n)]
        for _ in range(n//8):
            entries.append(((r.randrange(repeats),r.randrange(n)), r.randrange(n)))
        r.shuffle(entries)
        own=entries[r.randrange(len(entries))][0]
        a=tally(entries,vec,own);b=factor(entries,vec,own)
        assert a[:2]==b[:2]
        out.append(dict(seed=seed,width=width,repeats=repeats,flat_memberships=a[2],scored_memberships=b[2],groups=b[3],alias_roots=b[4]))
print(json.dumps(out,indent=2))
