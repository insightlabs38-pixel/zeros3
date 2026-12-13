import json,re,sys
from statistics import median
from collections import defaultdict
from pathlib import Path

d=defaultdict(dict)
for f in sys.argv[1:]:
    for line in Path(f).read_text().splitlines():
        if 'MA2844 shape=' not in line:continue
        r=dict(re.findall(r'(\w+)=([\w-]+)',line));key=r['arm'],int(r['pair'])
        assert key not in d[r['shape']]
        d[r['shape']][key]=r
assert set(d)=={'fresh-tiny','wide-tiny','wide-mid','wide'}
out={}
for k,m in sorted(d.items()):
    assert set(m)=={(a,i) for a in ('stock','trim','inline','hint') for i in range(6)}
    exact={}
    for f in ('rows','reps','hits','exact'):
        s={r[f] for r in m.values()};assert len(s)==1
        exact[f]=s.pop()
    ms={}
    for a in ('trim','inline','hint'):
        ms[a]={}
        for f in ('cpu','wall','alloc'):
            x,y=([int(m[z,i][f]) for i in range(6)] for z in ('stock',a))
            ms[a][f]=dict(stock=x,trial=y,ratio=median(b/a for a,b in zip(x,y)) if min(x)>0 else None,
                          wins=sum(b<a for a,b in zip(x,y)),owner_median=median(x),candidate_median=median(y))
    out[k]=dict(exact=exact,metrics=ms)
print(json.dumps(out,indent=2))
