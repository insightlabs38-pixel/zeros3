import json, re, sys
from collections import defaultdict
from pathlib import Path
from statistics import median

d=defaultdict(dict)
for path in map(Path,sys.argv[1:]):
    for l in path.read_text().splitlines():
        if ' MA2832 shape=' not in l: continue
        r=dict(re.findall(r'(\w+)=([\w-]+)',l))
        key=r['arm'],int(r['pair'])
        assert key not in d[r['shape']]
        d[r['shape']][key]=r
assert set(d)=={'tiny-empty','empty','pending','mixed'}
out={}
for k,m in sorted(d.items()):
    assert set(m)=={(a,i) for a in ('stock','empty','pending') for i in range(6)}
    exact={}
    for key in ('rows','marks','reps'):
        x={r[key] for r in m.values()}
        assert len(x)==1
        exact[key]=x.pop()
    assert (int(exact['marks'])>0)==(k=='mixed')
    result={}
    for key in ('alloc','cpu'):
        x=[int(m['stock',i][key]) for i in range(6)]
        result[key]={}
        for arm in ('empty','pending'):
            y=[int(m[arm,i][key]) for i in range(6)]
            result[key][arm]=dict(owner=x,candidate=y,ratio=median(b/a for a,b in zip(x,y)) if min(x)>0 else None,wins=sum(b<a for a,b in zip(x,y)),owner_median=median(x),candidate_median=median(y))
    out[k]=dict(exact=exact,metrics=result)
print(json.dumps(out,indent=2))
