#!/usr/bin/env python3
"""Copy-on-write leaf vectors for exact request-scoped roster snapshots."""
import bisect
import json
from pathlib import Path
import random
import sys

root=Path(sys.argv[1] if len(sys.argv)>1 else ".")
scope={}
exec(compile((root/"lr883/roster.py").read_text().split("\nfor label,xs in load",1)[0],"lr883/roster.py","exec"),scope)
CAP=256
def weight(row):
    k,i=row
    return 16+20+len(k)+len(i)

def open_rows(v):
    leaves=tuple(tuple(v[i:i+CAP]) for i in range(0,len(v),CAP))
    return leaves, tuple(a[0] for a in leaves)

def root_price(leaves):
    return 24*len(leaves)

def publish(view, row, add):
    leaves,fences=view
    i=max(0,bisect.bisect_right(fences,row)-1)
    old=leaves[i]
    p=bisect.bisect_left(old,row)
    if add:
        assert p==len(old) or old[p]!=row
        newer=old[:p]+(row,)+old[p:]
    else:
        assert p<len(old) and old[p]==row
        newer=old[:p]+old[p+1:]
    # Split overflow. Merge underfull adjacent leaves if they fit.
    left,right=i,i+1
    took=(newer,) if newer else ()
    if len(newer)>2*CAP:
        took=(newer[:CAP],newer[CAP:])
    elif newer and len(newer)<CAP//2 and i+1<len(leaves) and len(newer)+len(leaves[i+1])<=2*CAP:
        took=(newer+leaves[i+1],)
        right=i+2
    result=leaves[:left]+took+leaves[right:]
    anchors=fences[:left]+tuple(x[0] for x in took)+fences[right:]
    assert len(result)==len(anchors)
    return (result,anchors),root_price(result)+sum(weight(r) for a in took for r in a)

def seek(view,marker,n):
    leaves, anchors=view
    i=max(0,bisect.bisect_right(anchors,marker)-1)
    j=bisect.bisect_right(leaves[i],marker)
    out=[]; touches=1
    while i<len(leaves) and len(out)<n:
        out.extend(leaves[i][j:j+n-len(out)])
        i+=1;j=0
        if i<len(leaves) and len(out)<n:touches+=1
    return out,touches

def shared_debt(now,saved):
    live={id(a) for a in now[0]}; retain={}
    for old,_ in saved:
        retain.update((id(a),a) for a in old if id(a) not in live)
    return sum(weight(row) for leaf in retain.values() for row in leaf)+sum(root_price(a) for a,_ in saved)

def run(label,shape,base,mode):
    view=open_rows(base)
    flat=list(base)
    hold=[]
    rng=random.Random(326887)
    writes=0; debt=0; touches=[]; exact=0
    flat_held=[]; redo=0; delta=0
    start=0
    for step in range(256):
        if step%64==0:
            hold=hold[-1:]+[view]
            flat_held=flat_held[-1:]+[list(flat)]
        pos=(step%min(64,len(flat))) if mode=="clustered" else (step*433+11)%len(flat)
        key,uid=flat.pop(pos)
        view,charge=publish(view,(key,uid),False)
        writes+=charge
        new=(key, f"synthetic-{step:05d}".encode())
        bisect.insort(flat,new)
        view,charge=publish(view,new,True)
        writes+=charge
        debt=max(debt,shared_debt(view,hold))
        delta+=2
        if delta==32:
            redo+=sum(weight(x) for x in flat)
            delta=0
        for j,(active,oracle) in enumerate([(view,flat)]+list(zip(hold,flat_held))):
            k,u=oracle[rng.randrange(len(oracle))]
            if j==1:u=b"~"
            if j==2:k+=b"/"
            for marker in ((b"",b""),(k,u)):
                n=(1,32,1000)[step%3]
                i=bisect.bisect_right(oracle,marker)
                res,p=seek(active,marker,n)
                assert res==oracle[i:i+n],(mode,step,j,marker)
                exact+=1
                touches.append(p)
        if step%16==0:
            assert [x for a in view[0] for x in a]==flat
    live=sum(weight(r) for r in flat)+root_price(view[0])
    rolled=sorted(touches)[len(touches)*95//100-1]
    print(json.dumps(dict(family=label,shape=shape,mode=mode,rows=len(base),views=2,
        checked=exact,live=live,cow_write_bytes=writes,delta_rebuild_only=redo,
        max_two_captures_extra_bytes=debt,p95_leaf_touches=rolled),sort_keys=True),flush=True)

for label,keys in scope["load"](root):
    for mult in (1,11):
        base=scope["names"](keys,mult)
        for mode in ("clustered","spread"):
            run(label,mult,base,mode)
