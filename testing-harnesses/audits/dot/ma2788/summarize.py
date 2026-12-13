import json,re,sys
from collections import defaultdict
from pathlib import Path
from statistics import median

rx=re.compile(r'\b(\w+)=([\w-]+)')
data=defaultdict(dict)
for l in Path(sys.argv[1]).read_text().splitlines():
    if "MA2788 arm=" not in l: continue
    d=dict(rx.findall(l))
    shape=d.pop("budget"),d.pop("phase")
    k=d.pop("arm"),int(d.pop("pair"))
    assert k not in data[shape];data[shape][k]={k:int(v) for k,v in d.items()}
assert set(data)=={(x,y) for x in ("0","32") for y in ("0","1","2")}
result={}
for (budget,phase),vals in sorted(data.items()):
    arms=("owner","placebo","primary")
    assert len(vals)==18
    assert {d["requests"] for d in vals.values()}=={108}
    assert len({d["bytes"] for d in vals.values()})==1
    fields={}
    for k in ("cpu","wall","alloc","rows","hits"):
        a,p,b=([vals[x,i][k] for i in range(6)] for x in arms)
        def paired(z):return dict(values=z,median=median(z),
            ratio=median([j/i for i,j in zip(a,z)]) if min(a)>0 else None,
            losses=sum(j>i for i,j in zip(a,z)))
        fields[k]=dict(owner=a,placebo=paired(p),primary=paired(b))
    def gate(m):
        p,m=m["placebo"],m["primary"]
        return m["ratio"]>1.08 and m["losses"]>=5 and (p["ratio"]<=1.08 or p["losses"]<5)
    penalties=[k for k in ("cpu","wall") if gate(fields[k])]
    result[f"{budget}/{phase}"]=dict(metrics=fields,penalties=penalties)
print(json.dumps(result,indent=2))
