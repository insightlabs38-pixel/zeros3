import json,re,sys
from collections import defaultdict
from pathlib import Path
from statistics import median
rx=re.compile(r"\b(\w+)=([\w-]+)")
def map_rows(path):
    out=defaultdict(dict)
    for ln in Path(path).read_text().splitlines():
        if "MA2783 shape=" not in ln:continue
        d=dict(rx.findall(ln));k=(d.pop("arm"),d.pop("pair"))
        z=(d.pop("shape"), d.pop("hit"));sub=out[z]
        assert k not in sub;sub[k]=d
    return out
def exact_for(rows,count):
    info={}
    for k in ("checksum","requests","count"):
        v={d[k] for d in rows.values()};assert len(v)==1,(k,v);info[k]=v.pop()
    assert info["count"]==count
    return info
count=map_rows(sys.argv[2]);points={}
assert set(count)=={("large",z) for z in ("0","30","100")}
for (shape,hit),r in sorted(count.items()):
    assert len(r)==2; ex=exact_for(r,"true")
    a,b=(r[x,"count"] for x in ("stock","lazy"))
    points[hit]=dict(exact=ex,levels=[int(a["levels"]),int(b["levels"])],rows=[int(a["rows"]),int(b["rows"])])
data=map_rows(sys.argv[1]); results={}
assert set(data)=={(x,y) for x in ("large","archive") for y in ("0","30","100")}
for (shape,hit),r in sorted(data.items()):
    assert len(r)==12
    exact=exact_for(r,"false")
    assert all(d["levels"]=="0" for d in r.values())
    a,b=([r[x,str(i)] for i in range(6)] for x in ("stock","lazy"))
    measures={}
    for k in ("ns","cpu","alloc","rows"):
        x,y=([int(d[k]) for d in z] for z in (a,b))
        measures[k]=dict(stock=x,lazy=y,stock_med=median(x),lazy_med=median(y),
          ratio=median([j/i for i,j in zip(x,y)]) if min(x)>0 else None,
          losses=sum(j>i for i,j in zip(x,y)))
    gate=[k for k in ("ns","cpu") if measures[k]["ratio"]>1.08 and measures[k]["losses"]>=5]
    results[f"{shape}/{hit}"]=dict(exact=exact,measures=measures,gate=gate)
print(json.dumps(dict(paired=results,separate_counts=points),indent=2,sort_keys=True))
