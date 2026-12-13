import json, re, sys
from collections import defaultdict
from statistics import median
from pathlib import Path

d=defaultdict(dict)
for p in sys.argv[1:]:
    for l in Path(p).read_text().splitlines():
        if ' MA2826 shape=' not in l: continue
        r=dict(re.findall(r'(\w+)=([\w-]+)',l)); k=(r['arm'],int(r['pair']))
        assert k not in d[r['shape']]
        d[r['shape']][k]=r
assert set(d)=={'tiny','singleton','medium','mostly-hot','large','many'}
out={}
for k,m in sorted(d.items()):
    assert len(m)==12
    exact={}
    for f in ('rows','doomed','marks','reps'):
        x={r[f] for r in m.values()}
        assert len(x)==1
        exact[f]=x.pop()
    metrics={}
    for key in ('alloc','cpu'):
        a,b=([int(m[x,i][key]) for i in range(6)] for x in ('stock','indexed'))
        metrics[key]=dict(stock=a,indexed=b,ratio=median(y/x for x,y in zip(a,b)),wins=sum(y<x for x,y in zip(a,b)))
    out[k]=dict(exact=exact,metrics=metrics)
print(json.dumps(out,indent=2))
