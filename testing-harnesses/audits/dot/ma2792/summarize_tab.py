import json,re,sys
from collections import defaultdict
from pathlib import Path
from statistics import median

rx=re.compile(r'\b(\w+)=([\w-]+)')
def parse(path,tag,trace):
    rows=defaultdict(dict)
    for l in Path(path).read_text().splitlines():
        if tag+" shape=" not in l:continue
        d=dict(rx.findall(l));assert d.pop("trace")==str(trace).lower()
        k=d.pop("shape"),d.pop("budget"),d.pop("phase")
        arm,pair=d.pop("arm"),d.pop("pair")
        assert (arm,pair) not in rows[k]
        rows[k][arm,pair]={k:int(v) for k,v in d.items()}
    assert rows
    return rows

def same_names(r):
    for k in ("requests","bytes"):
        assert len({d[k] for d in r.values()})==1,k

tag,paired,counts=sys.argv[1:]
p,c=parse(paired,tag,False),parse(counts,tag,True)
out={}
counter_keys=("jobs","readats","stored","winreads","winbytes","opens")
for (s,b,phase),r in sorted(p.items()):
    same_names(r)
    assert all(x.get(m,0)==0 for x in r.values() for m in counter_keys)
    arms=sorted({a for a,_ in r})
    assert "stock" in arms and len(r)==6*len(arms)
    a0=[r["stock",str(i)] for i in range(6)]
    v={}
    for arm in arms:
        a1=[r[arm,str(i)] for i in range(6)]
        m={}
        for k in ("wall","cpu","alloc"):
            x,y=([a[k] for a in xs] for xs in (a0,a1))
            m[k]={"values":y,"ratio":median(j/i for i,j in zip(x,y)),
                  "wins":sum(j<i for i,j in zip(x,y))}
        v[arm]=m
    out["/".join((s,b,phase))]=v
g={}
for k,r in sorted(c.items()):
    same_names(r)
    g["/".join(k)]={f"{a}/{p}":{k:v for k,v in d.items() if k in counter_keys} for (a,p),d in r.items()}
print(json.dumps(dict(timing=out,diagnostics=g),indent=2))
