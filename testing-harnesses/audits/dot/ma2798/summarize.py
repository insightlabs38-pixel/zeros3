import json,re,sys
from collections import defaultdict
from statistics import median
from pathlib import Path
rows=defaultdict(dict)
for l in Path(sys.argv[1]).read_text().splitlines():
    if "MA2798 shape=" not in l:continue
    d=dict(re.findall(r"(\w+)=([\w-]+)",l))
    k=d.pop("shape"),d.pop("budget"),d.pop("phase")
    x=d.pop("arm"),int(d.pop("pair"))
    assert x not in rows[k];rows[k][x]={k:int(v) for k,v in d.items()}
assert len(rows)==16
out={}
for k,r in sorted(rows.items()):
    assert len(r)==18
    assert len({x["requests"] for x in r.values()})==len({x["bytes"] for x in r.values()})==1
    o={}
    for arm in ("owner","placebo","tiny"):
        z={}
        for f in ("cpu","wall","alloc"):
            a,b=([r[x,p][f] for p in range(6)] for x in ("owner",arm))
            z[f]=dict(vals=b,rs=median(y/x for x,y in zip(a,b)),wins=sum(y<x for x,y in zip(a,b)),diff=median(y-x for x,y in zip(a,b)))
        o[arm]=z
    out["/".join(k)]=o
print(json.dumps(out,indent=2))
