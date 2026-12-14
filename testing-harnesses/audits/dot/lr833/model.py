"""Deterministic exact row-count model for bounded early export dedup."""
from collections import Counter
from random import Random
import json

def compact(rows, sample, cap=65536):
    out=[]
    index=None
    chosen=False
    peak=0
    first=8192
    attempted=len(rows)>first
    if attempted:
        chosen=len({rows[i*16+sample(i)] for i in range(512)})<=384
    for i,v in enumerate(rows):
        if chosen and i==first:
            index=set(out)
            out=list(index)
        if index is not None:
            if v in index:continue
            if len(index)==cap:
                index=None
            else:
                index.add(v)
                peak=max(peak,len(index))
        out.append(v)
    assert sorted(set(out))==sorted(set(rows))
    return dict(chosen=chosen,final_rows=len(out),map_peak=peak,distinct=len(set(rows)),source=len(rows))

def periodic(r,n):
    return [0 if i%16==0 else i+1 for i in range(n)]

def mixed(r,n):
    return [r.randrange(900) if r.random()<0.8 else i+1000 for i in range(n)]

def clustered(r,n):
    return [i//31 for i in range(n)]

def alternating(r,n):
    return [r.randrange(100) if i<8192 else i+1000 for i in range(n)]

def wide(r,n):
    return [i for i in range(n)]

profiles={'period-alias':periodic,'mixed':mixed,'clustered':clustered,'phase-shift':alternating,'unique':wide}
out=[]
for seed in range(5):
    r=Random(seed+833)
    for name, fn in profiles.items():
        rows=fn(r,100000)
        out.append({'seed':seed,'profile':name,'stride':compact(rows,lambda i:0),
                    'dither':compact(rows,lambda i:(13*i+i//16)&15)})
print(json.dumps(out,indent=2))
