import json, re, sys
from collections import defaultdict
from pathlib import Path
from statistics import median
d=defaultdict(dict)
arms=('stock-direct','raw40-direct','stock-window','raw40-window')
for path in sys.argv[1:]:
    for l in Path(path).read_text().splitlines():
        if 'MA2838 pack=' not in l:continue
        r=dict(re.findall(r'(\w+)=([\w-]+)',l));k=r['pack']+'/'+r['shape'];key=r['arm'],int(r['pair'])
        assert key not in d[k]
        d[k][key]=r
assert len(d)==4
out={}
for k,m in sorted(d.items()):
    assert set(m)=={(arm,i) for arm in arms for i in range(6)}
    exact={}
    for f in ('rows','probes','exact'):
        v={r[f] for r in m.values()};assert len(v)==1
        exact[f]=v.pop()
    ms={}
    for comp in [('stock-direct','raw40-direct'),('stock-window','raw40-window'),('stock-direct','stock-window'),('raw40-direct','raw40-window')]:
        c={}
        for f in ('index_reads','bytes','disk','cpu','wall'):
            x,y=([int(m[z,i][f]) for i in range(6)] for z in comp)
            c[f]=dict(owner=x,candidate=y,ratio=median(b/a for a,b in zip(x,y)),wins=sum(b<a for a,b in zip(x,y)),owner_median=median(x),candidate_median=median(y))
        ms['/'.join(comp)]=c
    out[k]=dict(exact=exact,metrics=ms)
print(json.dumps(out,indent=2))
