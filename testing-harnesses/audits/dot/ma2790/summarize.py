import collections,json,re,statistics,sys
from pathlib import Path
src=Path(sys.argv[1]).read_text()
rows=collections.defaultdict(dict)
for l in src.splitlines():
    if "MA2790 pieces=" not in l:continue
    v=dict(re.findall(r"(\w+)=([\w-]+)",l))
    seq=rows[v["pieces"],v["mode"],v["shape"]]; k=int(v["pair"]),int(v["arm"])
    assert k not in seq
    seq[k]=v
assert len(rows)==27
out={}
for k,r in sorted(rows.items()):
    assert len(r)==18
    a=[]
    for arm in (0,1,2):
        t=[int(r[q,0]['ns']) for q in range(6)]
        e=[int(r[q,arm]['ns']) for q in range(6)]
        b=[int(r[q,arm]['alloc']) for q in range(6)]
        a.append(dict(ns=statistics.median(e),bytes=statistics.median(b),
                      ratio=statistics.median(y/x for x,y in zip(t,e)),
                      wins=sum(y<x for x,y in zip(t,e)),samples=e,allocs=b))
    out['/'.join(k)]=a
print(json.dumps(out,indent=2))
