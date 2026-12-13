import json,re,sys
from collections import defaultdict
from pathlib import Path
from statistics import median
rows=defaultdict(dict)
for l in Path(sys.argv[1]).read_text().splitlines():
    if "MA2811 version=" not in l:continue
    d=dict(re.findall(r"(\w+)=([\w-]+)",l))
    k=d.pop("version"),d.pop("rows")
    ix=d.pop("arm"),int(d.pop("pair"))
    assert ix not in rows[k]
    rows[k][ix]=d
assert set(rows)=={(v,str(n)) for v in ("1","2") for n in (16,4096,65536)}
o={}
for k,q in sorted(rows.items()):
    assert len(q)==18
    e={}
    for x in ("file","bytes","signed"):
        z={d[x] for d in q.values()};assert len(z)==1;e[x]=z.pop()
    m={}
    for arm in ("reserve","slab"):
        metrics={}
        for z in ("cpu","wall","alloc"):
            a,b=([int(q[w,p][z]) for p in range(6)] for w in ("stock",arm))
            metrics[z]=dict(stock=a,variant=b,ratio=median(y/x for x,y in zip(a,b)),wins=sum(y<x for x,y in zip(a,b)),delta=median(y-x for x,y in zip(a,b)))
        m[arm]=metrics
    o["/".join(k)]=dict(exact=e,metrics=m)
print(json.dumps(o,indent=2))
