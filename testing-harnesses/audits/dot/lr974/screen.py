"""Sampled-basis ranking over LR972's exact measured per-slice codec sizes."""
import gzip
import hashlib
import json
from pathlib import Path
import random
import sys

D=Path(__file__).resolve().parent
sys.path.insert(0,str(D.parent/"lr970"))
from screen import words,order,signed,zig

rows=json.loads((D.parent/"lr970"/"manifest.json").read_text())
costs={(x["family"],x["role"]):x for x in json.loads((D.parent/"lr972"/"costs.json").read_text())}
out=[]
for (family,role),rec in sorted(costs.items()):
    seq=sorted((r for r in rows if (r["family"],r["role"])==(family,role)),key=lambda r:r["step"])
    w=4 if seq[0]["dtype"]=="F32" else 2
    sign=1<<(8*w-1)
    raw=[(D.parent/"lr970"/"data"/p["file"]).read_bytes() for p in seq]
    assert all(hashlib.sha256(b).hexdigest()==p["sha256"] for b,p in zip(raw,seq,strict=True))
    v=[words(b,w) for b in raw]
    assert all(len(a)==len(v[0]) for a in v)
    for j,target in enumerate(v):
        candidates=[i for i in range(3) if i!=j]
        p={i:rec["sizes"][f"{j},{i}"] for i in candidates}
        best=min(p.values())
        nearest=min(candidates,key=lambda i:(abs(seq[j]["step"]-seq[i]["step"]),i))
        for count in (64,256,1024):
            for mode in ("one-frame","stratified"):
                for round in range(12):
                    rng=random.Random(974+round)
                    if mode=="one-frame":
                        first=rng.randrange(len(target)*w//16384)*(16384//w)
                        offsets=range(first,first+count)
                    else:
                        offsets=[rng.randrange(i*len(target)//count,(i+1)*len(target)//count) for i in range(count)]
                    touched=len({i*w//16384 for i in offsets})
                    def xor(k):
                        return sum((target[i]^v[k][i]).bit_count() for i in offsets),k
                    def ulp(k):
                        return sum(zig(signed(order(target[i],sign)-order(v[k][i],sign),sign)).bit_length()
                                   for i in offsets),k
                    xx=min(candidates,key=xor)
                    uu=min(candidates,key=ulp)
                    out.append(dict(family=family,role=role,j=j,n=count,mode=mode,round=round,
                                    touched=touched,best=best,near_excess=p[nearest]-best,
                                    xor_excess=p[xx]-best,ulp_excess=p[uu]-best))
(D/"observations.json.gz").write_bytes(gzip.compress((json.dumps(out,separators=(",",":"))+"\n").encode(),mtime=0))
assert len(out)==1944
for mode in ("one-frame","stratified"):
    for n in (64,256,1024):
        for label,pick in (("all",lambda r:True),("latest",lambda r:r["j"]==2)):
            e=[r for r in out if r["mode"]==mode and r["n"]==n and pick(r)]
            print(mode,n,label,len(e),f"windows={min(r['touched'] for r in e)}..{max(r['touched'] for r in e)}",
                  "excess",*[f"{k}={sum(r[k] for r in e)} ({sum(r[k]>0 for r in e)} misses)"
                    for k in ("near_excess","xor_excess","ulp_excess")])
