"""Placement invalidation with immutable surviving packs. No I/O measurements."""
from itertools import product
from random import Random
import json

def target_pack(packs, digest, want):
    if want is None:return None
    return next((i for i,(tier,records) in packs.items()
                 if tier==want and digest in records),None)

def classify(packs, plan, i):
    tier,records=packs[i]
    out=[0,0,0,0,0]
    for d in records:
        w=plan.get(d)
        owner=target_pack(packs,d,w)
        if w is None:out[3]+=1
        elif owner==i:out[0]+=1
        elif owner is not None:out[2]+=1
        else:out[1]+=1;out[4]|=1<<w
    return tuple(out)

def affected(prior,after,oldplan,newplan,tight):
    oldset,newset=set(prior),set(after)
    changed={i for i in oldset&newset if prior[i]!=after[i]}
    out=(newset-oldset)|changed
    ds=set(oldplan)|set(newplan)
    for tier,records in [*prior.values(),*after.values()]:ds.update(records)
    for d in ds:
        old,new=oldplan.get(d),newplan.get(d)
        p,q=target_pack(prior,d,old),target_pack(after,d,new)
        union={i for i,x in prior.items() if d in x[1]}|{i for i,x in after.items() if d in x[1]}
        if old!=new or (p is None)!=(q is None):
            out.update(union & newset)
        elif p!=q:
            if tight:out.update({p,q}&newset)
            else:out.update(union&newset)
        elif not tight and (changed | (oldset ^ newset)) & union:
            out.update(union&newset)
    return out

def check(prior,after,p,q):
    a={i:classify(prior,p,i) for i in prior}
    b={i:classify(after,q,i) for i in after}
    narrow=affected(prior,after,p,q,True);wide=affected(prior,after,p,q,False)
    assert narrow<=wide
    got={i:classify(after,q,i) if i in narrow else a[i] for i in after}
    assert got==b,(prior,after,p,q,narrow,got,b)
    return len(narrow),len(wide)

def states():
    n=0
    states=(None,0,1,2) # absent or present at one tier
    for places in product(states,repeat=5):
        p={i:(tier,(0,)) for i,tier in enumerate(places) if tier is not None}
        # Single append, retire, move or replacement of ordinal, plus policy flip.
        for slot,tier in product(range(6),states):
            q=p.copy()
            if tier is None:q.pop(slot,None)
            else:q[slot]=(tier,(0,))
            q=dict(sorted(q.items()))
            for prior,after in product(states,repeat=2):
                check(p,q,{0:prior},{0:after});n+=1
    return n

def multi():
    out=[]
    for what,sharing in product(('append','retire','tier-flip','reorder'),(1,4,16)):
        r=Random(f"1058:{what}:{sharing}")
        x=y=0;cases=80
        for _ in range(cases):
            n=64;nd=96; pre={i:(i%3,tuple(sorted({r.randrange(nd) for _ in range(sharing)}))) for i in range(n)}
            before={d:r.choice((None,0,1,2)) for d in range(nd)}
            after=before.copy();post=pre.copy();i=r.randrange(n)
            if what=='append':post[n]=(r.randrange(3),tuple(sorted({r.randrange(nd) for _ in range(sharing)})))
            if what=='retire':del post[i]
            if what=='tier-flip':after[r.randrange(nd)]=r.choice((None,0,1,2))
            if what=='reorder':
                pick=list(post);r.shuffle(pick);post={i:post[i] for i in pick}
            a,b=check(pre,post,before,after);x+=a;y+=b
        out.append(dict(mutation=what,records_per_pack=sharing,cases=cases,focused=x,conservative=y))
    return out

if __name__=='__main__':print(json.dumps(dict(exact_single_digest=states(),mixed=multi()),indent=2))
