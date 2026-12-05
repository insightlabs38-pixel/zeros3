#!/usr/bin/env python3
"""Finished-cache retention model; no engine regeneration or flash claim."""
from collections import defaultdict, namedtuple
from pathlib import Path
import csv,random,sys
PAGE=4096
HDR=32
REC=40
def rounded(n):
    return (n+PAGE-1)//PAGE*PAGE

def segment(items,size,target):
    out=[]
    cur=[]
    used=HDR
    for k in items:
        n=size[k]+REC
        if cur and used+n>target:
            out.append((tuple(cur),used,rounded(used)))
            cur=[];used=HDR
        cur.append(k);used+=n
    if cur:
        out.append((tuple(cur),used,rounded(used)))
    return out

def suffix(items,price,cap):
    used=0;keep=[]
    for x in items:
        n=price[x]
        if used+n>cap:
            break
        keep.append(x);used+=n
    return keep,used

def dense(items,size,cap,target):
    used=cur=0;keep=[];segments=0
    for k in items:
        m=size[k]+REC
        nex=cur+m if cur and cur+m<=target else HDR+m
        delta=rounded(nex)-(rounded(cur) if cur and nex==cur+m else 0)
        if used+delta>cap:break
        keep.append(k);used+=delta
        if not cur or nex!=cur+m:segments+=1
        cur=nex
    return keep,used,segments

def truth():
    r=random.Random(20261205)
    for _ in range(400):
        sizes={k:r.randrange(45,6400) for k in range(r.randrange(1,50))}
        items=list(sizes)
        r.shuffle(items)
        target=r.choice([4096,16384,65536])
        cap=r.randrange(1,250)*PAGE
        got,used,n=dense(items,sizes,cap,target)
        trials=[segment(items[:i],sizes,target) for i in range(len(items)+1)]
        want=max(i for i,g in enumerate(trials) if sum(z[2] for z in g)<=cap)
        assert got==items[:want] and used==sum(z[2] for z in trials[want]) and n==len(trials[want])
    return 400

def events(path):
    return list(csv.DictReader(path.open(),delimiter="\t"))

def main(root):
    o=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
    o.writerow(["family","history","demand","budget_B","target_B","policy","item_keys","alloc_B","segments","reqs","hits","hit_pct","missed_frame_B","reorganization_write_B"])
    print(f"LR40SIM exact_suffix_checks={truth()}",file=sys.stderr)
    for ds in sorted(root.iterdir()):
        tab=events(ds/"cold.tsv")
        size={v["key"]:int(v["frame_bytes"]) for v in tab}
        loose={v["key"]:int(v["alloc_bytes"]) for v in tab}
        kind={v["key"]:int(v["kind"]) for v in tab}
        trace=events(ds/"trace.tsv")
        insertion={}
        for r in trace:
            if r["phase"]=="cold" and r["op"]=="write":
                insertion.setdefault(r["key"],len(insertion))
        assert set(insertion)==set(size)
        sources={x:[r["key"] for r in trace if r["phase"]==x and r["op"] in ("hit","touch") and r["key"] in size] for x in ("warm","bounded")}
        demands={x:[r["key"] for r in trace if r["phase"]==x and r["op"]=="hit" and r["key"] in size] for x in ("warm","bounded")}
        alloc=sum(loose.values())
        for calibration,demand in (("warm","bounded"),("bounded","warm")):
            ages=dict(insertion)
            for j,k in enumerate(sources[calibration],start=len(ages)):
                ages[k]=j
            latest=sorted(ages,key=ages.__getitem__,reverse=True)
            req=demands[demand]
            if not req:continue
            for cap in sorted(set(min(alloc,n) for n in (64<<10,256<<10,1<<20,4<<20,16<<20))):
                for target in (16<<10,64<<10,256<<10,1<<20):
                    def emit(name,ks,b,n,rewrite):
                        assert b<=cap
                        ks=set(ks)
                        h=sum(k in ks for k in req)
                        waste=sum(size[k] for k in req if k not in ks)
                        o.writerow([ds.name,calibration,demand,cap,target,name,len(ks),b,n,len(req),h,round(100*h/len(req),3),waste,rewrite])
                    keep,used=suffix(latest,loose,cap)
                    emit("loose-key-lru",keep,used,len(keep),0)
                    keep,used,nseg=dense(latest,size,cap,target)
                    med=segment(keep,size,target)
                    assert len(med)==nseg and sum(x[2] for x in med)==used
                    emit("packed-key-rewrite",keep,used,nseg,sum(x[1] for x in med))
                    for grouping,shape in (("native",list(insertion)),("kind",sorted(insertion,key=lambda k:(kind[k],insertion[k])))):
                        groups=segment(shape,size,target)
                        age={i:max(ages[k] for k in g[0]) for i,g in enumerate(groups)}
                        size_g={i:g[2] for i,g in enumerate(groups)}
                        candidates=[i for i in range(len(groups)) if size_g[i]<=cap]
                        for style,rank in (
                            ("fifo",sorted(candidates,reverse=True)),
                            ("lru",sorted(candidates,key=lambda i:(age[i],i),reverse=True)),
                        ):
                            keep,used=suffix(rank,size_g,cap)
                            emit(f"packed-{grouping}-{style}",(k for i in keep for k in groups[i][0]),used,len(keep),0)
if __name__=="__main__":
    main(Path(sys.argv[1]))
