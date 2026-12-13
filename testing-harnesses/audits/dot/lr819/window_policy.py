import collections as c
import json
import random
import sys
from pathlib import Path

sys.path.insert(0,str(Path(__file__).parent.parent/"lr818"))
from ordinal_extent import cohort,packs,reqs

def replay(queries,sizes,policy,size,cap):
    out=c.Counter()
    for records in queries:
        entries=[]
        req=c.Counter()
        for f,a,b,_,_ in records:
            ix=next((i for i,(p,x,y) in enumerate(entries)
                     if p==f and x<=a and y>=b),None)
            if ix is not None:
                req["hits"]+=1
                if policy=="lru":
                    entries.append(entries.pop(ix))
                continue
            start=a&-size;end=min(sizes[f],max(start+size,b))
            assert end>=b
            if len(entries)>=cap:
                entries.pop(0);req["evictions"]+=1
            entries.append((f,start,end))
            req["reads"]+=1;req["bytes"]+=end-start
        if req["evictions"]:out["evicting_requests"]+=1
        out.update(req)
    return dict(out)

def natural(store,trace):
    loc,_,sz=packs(store)
    groups={"natural/whole":[],"natural/range":[]}
    for r in json.loads(Path(trace).read_text()):
        out=[]
        for row in r["Recs"] or []:
            key=bytes.fromhex(row["Key"].removeprefix("&"))
            candidates=[z for z in loc[key] if z[2]-row["Stored"]==row["Offset"]
                        and z[3]==row["Logical"] and z[4]==row["Codec"]]
            assert len(candidates)==1
            out.extend(candidates)
        groups["natural/"+r["Lane"]].append(out)
    return {k:(v,sz) for k,v in groups.items()}

def release(store,root,width):
    loc,_,sz=packs(store)
    q=[]
    for r in reqs(cohort(root,width),width):
        assert all(len(loc[k])==1 for k in r)
        q.append([loc[k][0] for k in r])
    return q,sz

def constructed(store,stay_hot):
    loc,_,sizes=packs(store)
    groups=c.defaultdict(list)
    size=131072
    for recs in loc.values():
        if len(recs)==1:
            r=recs[0];key=(r[0],r[1]&-size)
            if r[2]<=key[1]+size:
                groups[key].append(r)
    windows=sorted(k for k,v in groups.items() if len(v)>=12)
    assert len(windows)>24
    rng=random.Random(819)
    hot,cold=windows[:3],windows[3:]
    q=[]
    for i in range(96):
        scroll=rng.sample(cold,24)
        positions=[]
        for x in range(6):
            a,b=(hot[i%3],hot[i%3]) if stay_hot else (hot[(x+i)%3],hot[(x+i+1)%3])
            positions.extend([a,*scroll[4*x:4*x+4],b])
        seen=c.Counter()
        seq=[]
        for w in positions:
            v=seen[w];seen[w]+=1
            seq.append(groups[w][v])
        assert len(seq)==len(set(seq))
        q.append(seq)
    return q,sizes

if __name__=="__main__":
    root,tiny,wide,archive,trace=sys.argv[1:]
    cases=natural(archive,trace)
    cases["tiny/authored"]=release(tiny,root,64)
    cases["wide/authored"]=release(wide,root,65536)
    cases["tiny/synthetic-window-interleave"]=constructed(tiny,False)
    cases["tiny/synthetic-repeated-window"]=constructed(tiny,True)
    out={}
    for k,(q,sizes) in cases.items():
        out[k]=groups={}
        for size in (16384,131072):
            groups[size]={n:replay(q,sizes,n,size,cap) for n,cap in
                          (("fifo",8),("lru",8),("unbounded",1<<20))}
        assert all(len(r)==len(set(r)) for r in q) or k.startswith("natural/")
    print(json.dumps(out,sort_keys=True,indent=2))
