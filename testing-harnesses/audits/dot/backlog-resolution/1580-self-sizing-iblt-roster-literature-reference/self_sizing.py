#!/usr/bin/env python3
import csv, hashlib, math, os, random, struct, sys
from collections import deque
from pathlib import Path

root=Path(sys.argv[1]); out=Path(sys.argv[2]); out.mkdir(exist_ok=True)
rows=[]
for p in sorted(root.rglob("*")):
    if not p.is_file() or p.is_symlink(): continue
    rel=p.relative_to(root).as_posix().encode()
    raw=p.read_bytes(); digest=hashlib.sha256(raw).digest()
    fp=hashlib.sha256(b"named-file-id-v1\0"+struct.pack(">I",len(rel))+rel+struct.pack(">Q",len(raw))+digest).digest()
    rows.append((rel,len(raw),digest,fp))
ids=[int.from_bytes(r[3],"big") for r in rows]
assert len(ids)==len(set(ids))
inventory=hashlib.sha256()
for rel,n,h,fp in rows:
    inventory.update(struct.pack(">I",len(rel))+rel+struct.pack(">Q",n)+h+fp)
(out/"inventory.txt").write_text(f"root=Go toolchain src\nfiles={len(rows)}\nbytes={sum(x[1] for x in rows)}\nsha256={inventory.hexdigest()}\n")

def mapping(x,seed,m,k=3):
    # Uniform distinct cells under independent ideal hash output; modular rejection.
    raw=x.to_bytes(32,"big"); sb=seed.to_bytes(8,"big")
    used=[]; block=0; limit=(1<<64)-((1<<64)%m)
    while len(used)<k:
        a=hashlib.sha256(b"map-v1"+sb+raw+block.to_bytes(4,"big")).digest();block+=1
        for v in struct.unpack(">4Q",a):
            if v>=limit: continue
            p=v%m
            if p not in used: used.append(p)
            if len(used)==k: break
    return used
def check(x,seed):
    return int.from_bytes(hashlib.sha256(b"check-v1"+seed.to_bytes(8,"big")+x.to_bytes(32,"big")).digest()[:8],"big")
def add(c,xs,hs,m,seed,items):
    for x,sign in items:
        h=check(x,seed)
        for i in mapping(x,seed,m):
            c[i]+=sign;xs[i]^=x;hs[i]^=h
def build(items,m,seed):
    c=[0]*m;xs=[0]*m;hs=[0]*m;add(c,xs,hs,m,seed,items)
    return c,xs,hs
def estimate(c,k=3):
    m=len(c);return (m*sum(x*x for x in c)-sum(c)**2)/(k*(m-k))
def decode(sketch,m,seed):
    c,xs,hs=sketch
    q=deque(i for i in range(m) if abs(c[i])==1)
    out={}
    while q:
        i=q.popleft()
        if abs(c[i])!=1 or hs[i]!=check(xs[i],seed): continue
        x=xs[i]; loc=mapping(x,seed,m)
        if i not in loc:continue
        sign=c[i]
        if x in out: return False,out
        out[x]=sign;h=hs[i]
        for j in loc:
            c[j]-=sign;xs[j]^=x;hs[j]^=h
            if abs(c[j])==1:q.append(j)
    return not any(c) and not any(xs) and not any(hs),out
def exact_check(ok,got,diff):
    if ok and got!=diff: raise AssertionError("incorrect successful decode")
def trial(diff,m,seed,alpha,stock):
    original=build(diff.items(),m,seed);dhat=estimate(original[0]);ok,got=decode(original,m,seed);exact_check(ok,got,diff)
    first=m*48+32
    if ok:return dhat,True,0,True,first,1,False
    # Conservative paper-shaped sizing, not claimed failure-probability bound for this finite implementation.
    m2=max(4,math.ceil(alpha*dhat))
    if first+m2*48+32>=stock:return dhat,False,m2,False,first+stock,2,True
    ok2,got2=decode(build(diff.items(),m2,seed+1000000),m2,seed+1000000);exact_check(ok2,got2,diff)
    return dhat,False,m2,ok2,first+m2*48+32+(0 if ok2 else stock),2+(not ok2),not ok2
def doubling(diff,m,seed,stock):
    total=0;rounds=0
    while True:
        sz=m*48+32
        if total+sz>=stock:return total+stock,rounds+1,True
        rounds+=1;total+=sz
        ok,got=decode(build(diff.items(),m,seed+rounds+10000000),m,seed+rounds+10000000)
        exact_check(ok,got,diff)
        if ok:return total,rounds,False
        m*=2
def changes(d,kind):
    rng=random.Random(158000+d)
    # Controlled synthetic metadata modifications on a genuine named-file inventory, not new file content.
    if kind=="balanced": rem=d//2;new=d-rem
    elif kind=="remove":rem=d;new=0
    else:rem=0;new=d
    pick=rng.sample(ids,max(rem,new))
    removed=pick[:rem]
    inserted=[int.from_bytes(hashlib.sha256(b"controlled-identity-change"+x.to_bytes(32,"big")+i.to_bytes(8,"big")).digest(),"big") for i,x in enumerate(pick[:new])]
    assert not (set(inserted)&set(ids))
    signs={x:-1 for x in removed}|{x:1 for x in inserted}
    return signs, len(ids)-rem+new
# Exact full two-set sketch subtraction control vs difference-only algebra used for trials.
for m in [64,256,512]:
    diff,_=changes(32,"balanced");orig=set(ids);other=(orig-{x for x,s in diff.items() if s<0})|{x for x,s in diff.items() if s>0}
    c,x,h=build(((i,1) for i in other),m,195);add(c,x,h,m,195,((i,-1) for i in orig))
    assert (c,x,h)==build(diff.items(),m,195)
with (out/"runs.tsv").open("w") as f:
    w=csv.writer(f,delimiter="\t",lineterminator="\n");w.writerow(["d","kind","m","seed","dhat","first_ok","m2","second_ok","self_bytes","self_rounds","self_fallback","doubling_bytes","doubling_rounds","doubling_fallback","full_bytes"])
    for d in [0,4,32,256,2048,8192]:
      if d>len(ids):continue
      for kind in (["balanced"] if d==0 else ["balanced","remove","insert"]):
        diff,target=changes(d,kind);full=36*target+32
        for m,alpha in [(64,2.2),(256,1.8),(512,1.6)]:
          for i in range(12):
            seed=i+195
            r=trial(diff,m,seed,alpha,full);db=doubling(diff,m,seed,full)
            w.writerow([d,kind,m,seed,f"{r[0]:.6f}",*[int(v) if isinstance(v,bool) else v for v in r[1:]],*[int(v) if isinstance(v,bool) else v for v in db],full])
print(f"exact self-sizing reference, genuine inventory {len(rows)} rows")
