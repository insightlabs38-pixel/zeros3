from pathlib import Path
from statistics import median
from collections import defaultdict
import sys

rows={}; proofs=defaultdict(set)
for l in Path(sys.argv[1]).read_text().splitlines():
    if l.startswith("HOLDOUT139 "):
        _,asset,gc,round_,tag=l.split()
    if l.startswith("EVIDENCE139\t"):
        _,shape,heap,n,width,raw,charge,us,retained,alloc,pack,body=l.split("\t")
        rows[asset,gc,round_,tag]=int(us),int(alloc)
        proofs[asset].add((raw,pack,body))
assert all(len(x)==1 for x in proofs.values())
for asset,gc in sorted({(a,g) for a,g,_,_ in rows}):
    for tag in ('base','logical','both'):
        pairs=[(v,rows[a,g,r,"base"]) for (a,g,r,t), v in rows.items()
               if (a,g,t)==(asset,gc,tag) and (a,g,r,"base") in rows]
        if not pairs:continue
        q=[a[0]/b[0] for a,b in pairs]
        print(asset,gc,tag,len(pairs),round(median(a[0] for a,b in pairs)/1000,3),
             *[round(f(q),3) for f in (min,median,max)],round(median(a[1] for a,b in pairs)), next(iter(proofs[asset]))[0])
