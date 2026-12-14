#!/usr/bin/env python3
"""Exact ordered pack-boundary model. No filesystem simulation."""
from collections import Counter
import json
import random

BLOCK,FRAME,ENVELOPE=4096,44,80
def rounded(n):
    return (n+BLOCK-1)//BLOCK*BLOCK

def ref(rows,target,existing):
    done,pending=[],[]
    raw=0
    for logical,packed in rows:
        pending.append((logical,packed))
        raw+=logical+FRAME
        if raw>=target:
            done.append(pending)
            pending=[]
            raw=0
    if pending:
        if raw>=target//8 or existing and not done:
            done.append(pending)
        elif done:
            done[-1]+=pending
        else:
            return sum(rounded(a) for a,_ in pending),0
    charge=sum(rounded(ENVELOPE+sum(b for _,b in x)) for x in done)
    return charge,charge

def projected(rows,target,existing,split_tail):
    done,batches,prev,stored,raw=0,0,0,0,0
    loose=0
    for logical,price in rows:
        raw+=logical+FRAME
        stored+=price
        if batches==0:
            loose+=rounded(logical)
        if raw>=target:
            if batches:
                done+=rounded(prev+ENVELOPE)
            prev,stored=stored,0
            raw=0
            batches+=1
    if batches:
        if split_tail and raw>=target//8:
            done+=rounded(prev+ENVELOPE)+rounded(stored+ENVELOPE)
        else:
            done+=rounded(prev+stored+ENVELOPE)
    elif stored:
        if existing or raw>=target//8:
            done+=rounded(stored+ENVELOPE)
        else:
            return loose,0
    return done,done

def main():
    r=random.Random(858)
    out={}
    for target in (1<<20,64<<20):
        for existing in (False,True):
            c=Counter()
            for _ in range(1024):
                want=r.randrange(0,5*target)
                rows=[]
                total=0
                while total<want:
                    logical=r.randrange(512,256<<10)
                    packed=r.randrange(128,logical)+96
                    rows.append((logical,packed))
                    total+=logical+FRAME
                x=ref(rows,target,existing)
                a=projected(rows,target,existing,False)
                b=projected(rows,target,existing,True)
                assert b==x
                assert a[0]<=x[0]
                c.update(cases=1,underpriced=a!=x,missing_bytes=x[0]-a[0])
                c["max_missing_bytes"]=max(c["max_missing_bytes"],x[0]-a[0])
            out[f"{target}:{existing}"]=dict(c)
    # Same records, explicit shape: reaching the target and leaving
    # a tail large enough for its own pack.
    rows=[(250000,131072)]*6
    assert projected(rows,1<<20,False,True)==ref(rows,1<<20,False)
    assert projected(rows,1<<20,False,False)[0]<ref(rows,1<<20,False)[0]
    print(json.dumps(out,indent=2))
if __name__=="__main__":
    main()
