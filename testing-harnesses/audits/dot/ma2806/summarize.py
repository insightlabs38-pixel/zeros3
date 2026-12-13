import json,re,sys
from collections import defaultdict
from statistics import median
from pathlib import Path
rows=defaultdict(dict)
for l in Path(sys.argv[1]).read_text().splitlines():
    if "MA2806 shape=" not in l:continue
    d=dict(re.findall(r"(\w+)=([\w-]+)",l))
    k=d.pop("version"),d.pop("shape")
    a=d.pop("arm"),int(d.pop("pair"))
    assert a not in rows[k];rows[k][a]=d
assert set(rows)=={(str(v),s) for v in (1,2) for s in ("short","edge","crossing","dense","mixed")}
out={}
for k,r in sorted(rows.items()):
    assert len(r)==12
    exact={}
    for f in ("rows","encoded","bytes","sha","body"):
        a={d[f] for d in r.values()};assert len(a)==1,(k,f,a);exact[f]=a.pop()
    z={}
    for f in ("wall","cpu","alloc"):
        a,b=([int(r[n,i][f]) for i in range(6)] for n in ("stock","slab"))
        z[f]=dict(stock=a,slab=b,ratio=median(y/x for x,y in zip(a,b)) if min(a)>0 else None,
                  wins=sum(y<x for x,y in zip(a,b)),delta=median(y-x for x,y in zip(a,b)))
    out["/".join(k)]=dict(exact=exact,timing=z)
print(json.dumps(out,indent=2))
