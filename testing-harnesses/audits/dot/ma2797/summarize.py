import json,re,collections,statistics as st,sys
from pathlib import Path
rows=collections.defaultdict(dict)
for l in Path(sys.argv[1]).read_text().splitlines():
    if "MA2797 shape=" not in l:continue
    d=dict(re.findall(r"(\w+)=([\w-]+)",l))
    pair,n=d.pop("pair").split("-cache")
    k=d.pop("shape"),d.pop("lane"),n
    x=d.pop("arm"),int(pair)
    assert x not in rows[k]
    rows[k][x]={k:int(v) for k,v in d.items()}
assert len(rows)==8
out={}
for k,r in sorted(rows.items()):
    assert len(r)==12
    for f in ("requests","bytes"):
        assert len(set(d[f] for d in r.values()))==1
    z={}
    for f in ("cpu","wall","alloc"):
        a,b=([r[n,i][f] for i in range(6)] for n in ("stock","uniform"))
        z[f]=dict(stock=a,uniform=b,ratio=st.median(y/x for x,y in zip(a,b)),
                  wins=sum(y<x for x,y in zip(a,b)),delta=st.median(y-x for x,y in zip(a,b)))
    out["/".join(k)]=z
print(json.dumps(out,indent=2))
