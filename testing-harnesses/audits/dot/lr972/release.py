"""Small exact layout oracle over verified LR970 byte costs, not a native layout."""
from itertools import product
import hashlib
import json
from pathlib import Path
import sys

D=Path(__file__).resolve().parent
sys.path.insert(0,str(D.parent/"lr970"))
from screen import one, lanes, words, META, Z
import zlib

N=16384
EDGE=64  # model: extra parent content identity and recipe descriptor

def measure(items):
    data=[(D.parent/"lr970"/"data"/x["file"]).read_bytes() for x in items]
    assert all(hashlib.sha256(b).hexdigest()==x["sha256"] for b,x in zip(data,items,strict=True))
    assert all(x["dtype"]==items[0]["dtype"] for x in items)
    dtype=items[0]["dtype"]
    w=4 if dtype=="F32" else 2
    sizes={}
    for j,t in enumerate(data):
        sizes[j,-1]=sum(META+min(len(b),len(zlib.compress(lanes(words(b,w),w),Z)))
            for b in (t[off:off+N] for off in range(0,len(t),N)))
        for i,r in enumerate(data):
            if i==j:continue
            arms={}
            for off in range(0,len(t),N):
                values,_=one(t[off:off+N],r[off:off+N],dtype)
                for arm,val in values.items():
                    if arm not in ("raw","independent"):
                        arms[arm]=arms.get(arm,0)+val
            sizes[j,i]=min(arms.values())+EDGE
    return sizes

def chain(layout,j):
    active=[]
    while j>=0:
        if j in active or layout[j]==-2:return ()
        active.append(j)
        j=layout[j]
    return tuple(active)

def cost(layout,visible,sizes):
    chains=[chain(layout,v) for v in visible]
    if not all(chains):return None
    touched=set().union(*chains)
    cost={j:sizes[j,layout[j]] for j in touched}
    return sum(cost.values()),len(touched-set(visible)),max(
        sum(cost[j] for j in seq)/sizes[v,-1] for v,seq in zip(visible,chains,strict=True))

def choose(visible,sizes,cap=1e9,past=False,depth=3):
    best=None
    for layout in product(*(tuple(x for x in range(-2,3) if x!=j and (not past or x<j)) for j in range(3))):
        charge=cost(layout,visible,sizes)
        if charge is None or charge[-1]>cap:continue
        if any(len(chain(layout,v))>depth for v in visible):continue
        total,hidden,worst=charge
        score=total,hidden,worst,layout
        if best is None or score<best:best=score
    assert best is not None
    return best

def main():
    rows=json.loads((D.parent/"lr970"/"manifest.json").read_text())
    output=[]
    for family in sorted({r["family"] for r in rows}):
        for role in ("embedding","attention","mlp"):
            items=sorted((r for r in rows if (r["family"],r["role"])==(family,role)),key=lambda x:x["step"])
            assert len(items)==3
            sizes=measure(items)
            keep_all=(0,1,2)
            all_layout=choose(keep_all,sizes)[3]
            cases={}
            for v in (keep_all,(1,2),(0,2),(2,)):
                name=",".join(map(str,v))
                base=sum(sizes[j,-1] for j in v)
                cases[name]=dict(independent=base,no_rewrite=cost(all_layout,v,sizes),
                    best=choose(v,sizes),past=choose(v,sizes,past=True),
                    one_hop=choose(v,sizes,depth=2),cold_cap=choose(v,sizes,cap=1.20))
                assert cases[name]["best"][0]<=base
            output.append(dict(family=family,role=role,sizes={f"{j},{i}":v for (j,i),v in sizes.items()},cases=cases))
            print(family,role,"full",cases["0,1,2"],"drop oldest",cases["1,2"],"head",cases["2"],flush=True)
    (D/"costs.json").write_text(json.dumps(output,indent=2)+"\n")

if __name__=="__main__":
    main()
