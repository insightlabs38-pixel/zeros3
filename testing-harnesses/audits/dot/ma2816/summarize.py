import json,re,sys
from collections import defaultdict
from pathlib import Path
from statistics import median
rows=defaultdict(dict)
for l in Path(sys.argv[1]).read_text().splitlines():
    m=re.search(r'(MA2808 shape=|MA2811 version=)',l)
    if not m: continue
    d=dict(re.findall(r"(\w+)=([\w-]+)",l[m.start():]))
    k=d.pop("version"),d.pop("shape","seal")
    ix=d.pop("arm"),int(d.pop("pair"))
    assert ix not in rows[k]
    rows[k][ix]=d
assert set(rows)=={(v,s) for v in ("1","2") for s in ("short","dense","real-compressed","seal")}
out={}
for k,r in sorted(rows.items()):
    assert len(r)==12,(k,len(r))
    e={}
    for field in ("rows","encoded","body","file","bytes","signed"):
        if field not in next(iter(r.values())):continue
        a={x[field] for x in r.values()};assert len(a)==1,(k,field,a);e[field]=a.pop()
    metrics={}
    for field in (("cpu","wall","alloc") if k[1]=="seal" else ("pub_cpu","pub_wall","pub_alloc","build_cpu")):
        x,y=([int(r[a,p][field]) for p in range(6)] for a in ("stock","observed"))
        metrics[field]=dict(owner=x,observed=y,ratio=median(b/a for a,b in zip(x,y)) if min(x)>0 else None,
                            wins=sum(b<a for a,b in zip(x,y)),delta=median(b-a for a,b in zip(x,y)))
    out["/".join(k)]=dict(exact=e,metrics=metrics)
print(json.dumps(out,indent=2))
