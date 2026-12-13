import json,re,sys
from collections import defaultdict
from pathlib import Path
from statistics import median

d=defaultdict(dict)
for path in sys.argv[1:]:
    for l in Path(path).read_text().splitlines():
        if 'MA2837 pack=' not in l:continue
        r=dict(re.findall(r'(\w+)=([\w-]+)',l));k=r['arm'],int(r['pair'])
        assert k not in d[r['pack']]
        d[r['pack']][k]=r
assert len(d)==2
out={}
for p,m in sorted(d.items()):
    assert set(m)=={(arm,i) for arm in ('stock','raw40') for i in range(6)}
    exact={}
    for f in ('rows','probes','exact'):
        v={r[f] for r in m.values()}
        assert len(v)==1
        exact[f]=v.pop()
    ms={}
    for f in ('bytes','disk','cpu','wall'):
        x,y=([int(m[z,i][f]) for i in range(6)] for z in ('stock','raw40'))
        ms[f]=dict(owner=x,candidate=y,ratio=median(b/a for a,b in zip(x,y)),wins=sum(b<a for a,b in zip(x,y)),owner_median=median(x),candidate_median=median(y))
    out[p]=dict(exact=exact,metrics=ms)
print(json.dumps(out,indent=2))
