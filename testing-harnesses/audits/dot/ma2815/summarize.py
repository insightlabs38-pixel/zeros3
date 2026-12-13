import json,re,sys
from collections import defaultdict
from statistics import median
from pathlib import Path
out={}
data=defaultdict(dict)
for l in Path(sys.argv[1]).read_text().splitlines():
    if "MA2815 hit=" not in l:continue
    d=dict(re.findall(r"(\w+)=([\w-]+)",l))
    lane=d.pop("hit");k=d.pop("arm"),int(d.pop("pair"))
    assert k not in data[lane];data[lane][k]=d
assert set(data)=={"0","30","100"}
for k,r in sorted(data.items()):
    assert len(r)==24
    exact={}
    for f in ("held","rows","body","file","signed"):
        vals={x[f] for x in r.values()};assert len(vals)==1,(k,f,vals);exact[f]=vals.pop()
    m={}
    for a in ("owner","placebo","broad","scoped"):
        o={}
        for f in ("pub_cpu","pub_wall","pub_alloc"):
            x,y=([int(r[n,p][f]) for p in range(6)] for n in ("owner",a))
            o[f]=dict(samples=y,ratio=median(b/a for a,b in zip(x,y)),wins=sum(b<a for a,b in zip(x,y)),delta=median(b-a for a,b in zip(x,y)))
        m[a]=o
    out[k]=dict(exact=exact,metrics=m)
print(json.dumps(out,indent=2))
