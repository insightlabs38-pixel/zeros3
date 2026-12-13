import json,re,sys
from collections import defaultdict
from statistics import median
from pathlib import Path
d=defaultdict(dict)
for l in Path(sys.argv[1]).read_text().splitlines():
    if "MA2817 shape=" not in l:continue
    x=dict(re.findall(r"(\w+)=([\w-]+)",l))
    k=x.pop("version"),x.pop("shape")
    a=x.pop("arm"),int(x.pop("pair"))
    assert a not in d[k];d[k][a]=x
assert len(d)==6
out={}
for k,r in sorted(d.items()):
    assert len(r)==18
    exact={}
    for z in ("rows","encoded","body","file","bytes","signed"):
        vals={x[z] for x in r.values()};assert len(vals)==1,(k,z,vals);exact[z]=vals.pop()
    metrics={}
    for arm in ("owner","placebo","expected"):
        a={}
        for z in ("build_cpu","build_wall","build_alloc","pub_cpu","pub_wall","pub_alloc"):
            x,y=([int(r[n,p][z]) for p in range(6)] for n in ("owner",arm))
            a[z]=dict(samples=y,ratio=median(b/a for a,b in zip(x,y)),wins=sum(b<a for a,b in zip(x,y)),delta=median(b-a for a,b in zip(x,y)))
        metrics[arm]=a
    out["/".join(k)]=dict(exact=exact,metrics=metrics)
print(json.dumps(out,indent=2))
