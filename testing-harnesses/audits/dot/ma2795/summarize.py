from pathlib import Path
from collections import defaultdict
from statistics import median
import re,sys,json

def records(p):
    rows=defaultdict(dict);tr={}
    for l in Path(p).read_text().splitlines():
        v=dict(re.findall(r"(\w+)=([\w-]+)",l))
        if "MA2795 shape=" in l:
            k=v.pop("shape"),v.pop("hit")
            x=v.pop("arm"),v.pop("pair")
            assert x not in rows[k]
            rows[k][x]=v
        elif "MA2795 trace=" in l:
            k=v.pop("mode")
            if v["trace"]=="true":
                assert k not in tr;tr[k]=v
            else:
                assert v["repeated"]==v["reused"]=="0"
    return rows,tr
c,t=records(sys.argv[2]);p,_=records(sys.argv[1])
assert set(t)=={"stock","reuse"}
assert t["stock"]["reused"]==t["reuse"]["repeated"]=="0"
assert t["stock"]["repeated"]==t["reuse"]["reused"] and int(t["stock"]["repeated"])>0
for data,z in ((c,2),(p,12)):
    for k,r in data.items():
        assert len(r)==z
        for f in ("sha256","single_rows","batch_rows","found"):
            assert len({d[f] for d in r.values()})==1,(k,f)
out={}
for k,r in sorted(p.items()):
    result={}
    for f in ("single_ns","batch_ns","single_cpu_ns","batch_cpu_ns","open_alloc"):
        a,b=([int(r[x,str(i)][f]) for i in range(6)] for x in ("stock","reuse"))
        result[f]=dict(stock=a,reuse=b,ratio=median(y/x for x,y in zip(a,b)),wins=sum(y<x for x,y in zip(a,b)))
    out["/".join(k)]=result
print(json.dumps(dict(paired=out,counts=t),indent=2))
