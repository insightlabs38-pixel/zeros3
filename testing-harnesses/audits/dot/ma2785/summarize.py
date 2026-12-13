import json,re,sys
from collections import defaultdict
from pathlib import Path
from statistics import median
rx=re.compile(r"\b(\w+)=([\w-]+)")
def map_rows(path):
    out=defaultdict(dict)
    for ln in Path(path).read_text().splitlines():
        if "MA2785 shape=" not in ln:continue
        d=dict(rx.findall(ln));k=(d.pop("arm"),d.pop("pair"))
        z=(d.pop("shape"), d.pop("hit"));sub=out[z]
        assert k not in sub;sub[k]=d
    return out
def exact_for(rows):
    info={}
    for k in ("checksum","requests"):
        v={d[k] for d in rows.values()};assert len(v)==1,(k,v);info[k]=v.pop()
    return info
data=map_rows(sys.argv[1]); results={}
assert set(data)=={(x,y) for x in ("large","archive","single","cold") for y in ("0","30","100")}
for (shape,hit),r in sorted(data.items()):
    assert len(r)==12
    exact=exact_for(r)
    a,b=([r[x,str(i)] for i in range(6)] for x in ("owner","lazy"))
    measures={}
    for k in ("ns","cpu","alloc","rows"):
        x,y=([int(d[k]) for d in z] for z in (a,b))
        measures[k]=dict(owner=x,lazy=y,owner_med=median(x),lazy_med=median(y),
          ratio=median([j/i for i,j in zip(x,y)]) if min(x)>0 else None,
          losses=sum(j>i for i,j in zip(x,y)))
    gate=[k for k in ("ns","cpu") if measures[k]["ratio"]>1.08 and measures[k]["losses"]>=5]
    results[f"{shape}/{hit}"]=dict(exact=exact,measures=measures,gate=gate)
print(json.dumps(dict(paired=results),indent=2,sort_keys=True))
