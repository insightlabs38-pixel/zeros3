from pathlib import Path
from collections import defaultdict
from statistics import median
import re,sys,json

def parse(p,trace,n):
    out=defaultdict(dict)
    for line in Path(p).read_text().splitlines():
        if "MA2792 shape=" not in line:continue
        d=dict(re.findall(r"(\w+)=([\w-]+)",line))
        assert d.pop("trace")==str(trace).lower()
        assert d.pop("arm")=="stock"
        p,q=d.pop("pair").split("-q")
        k=d.pop("shape"), d.pop("budget"), d.pop("phase")
        assert (p,q) not in out[k]
        out[k][p,q]={k:int(v) for k,v in d.items()}
    assert len(out)==(6 if trace else 12)
    for k,r in out.items():
        assert len(r)==4*n,(k,len(r))
        for f in ("requests","bytes"):
            assert len({d[f] for d in r.values()})==1
    return out

timing=parse(sys.argv[1],False,6);raw=parse(sys.argv[2],True,3)
choices=("4096","16384","65536","131072")
m={}
for k,r in sorted(timing.items()):
    m["/".join(k)]=out={}
    for q in choices:
        metrics={}
        for f in ("wall","cpu","alloc"):
            x,y=([r[str(p),z][f] for p in range(6)] for z in ("131072",q))
            metrics[f]=dict(values=y,ratio=median(b/a for a,b in zip(x,y)),wins=sum(b<a for a,b in zip(x,y)))
        out[q]=metrics
c={}
for k,r in sorted(raw.items()):
    c["/".join(k)]={q:{f:[r[f"count-{p}",q][f] for p in range(3)] for f in ("winreads","winbytes","readats")} for q in choices}
print(json.dumps(dict(timing=m,counters=c),indent=2))
