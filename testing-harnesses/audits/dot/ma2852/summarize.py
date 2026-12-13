import json,re,sys
from collections import defaultdict
from pathlib import Path
from statistics import median

d=defaultdict(dict)
for p in sys.argv[1:]:
    for l in Path(p).read_text().splitlines():
        if 'MA2852 shape=' not in l:continue
        r=dict(re.findall(r'(\w+)=([\w-]+)',l));k=r['arm'],int(r['pair'])
        assert k not in d[r['shape']]
        d[r['shape']][k]=r
arms=('stock','column','no-open','heat')
assert set(d)=={'active-mid','mixed-mid','mixed-dense','stable-mid'}
out={}
for k,v in sorted(d.items()):
    assert set(v)=={(a,i) for a in arms for i in range(6)}
    e={}
    for f in ('rows','attempts','replaced'):
        x={r[f] for r in v.values()};assert len(x)==1;e[f]=x.pop()
    ms={}
    for a in arms[1:]:
        ms[a]={}
        for key in ('cpu','alloc','builds'):
            x,y=([int(v[z,i][key]) for i in range(6)] for z in ('stock',a))
            ms[a][key]=dict(stock=x,trial=y,ratio=median(b/c for c,b in zip(x,y)) if min(x)>0 else None,
                         stock_median=median(x),trial_median=median(y),wins=sum(b<c for c,b in zip(x,y)))
    out[k]=dict(exact=e,metrics=ms)
print(json.dumps(out,indent=2))
