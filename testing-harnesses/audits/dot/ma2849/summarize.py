import json,re,sys
from collections import defaultdict
from pathlib import Path
from statistics import median

d=defaultdict(dict)
for p in sys.argv[1:]:
 for l in Path(p).read_text().splitlines():
    if 'MA2849 shape=' not in l:continue
    r=dict(re.findall(r'(\w+)=([\w-]+)',l));k=r['arm'],int(r['pair'])
    assert k not in d[r['shape']]
    d[r['shape']][k]=r
assert set(d)=={'mid','dense'}
out={}
for cell,r in d.items():
 assert set(r)=={(a,i) for a in ('stock','column') for i in range(6)}
 exact={}
 for f in ('rows','attempts','added'):
    v={t[f] for t in r.values()};assert len(v)==1;exact[f]=v.pop()
 metrics={}
 for f in ('alloc','cpu'):
    x,y=([int(r[a,i][f]) for i in range(6)] for a in ('stock','column'))
    metrics[f]=dict(stock=x,column=y,ratio=median(b/a for a,b in zip(x,y)),wins=sum(b<a for a,b in zip(x,y)),stock_median=median(x),column_median=median(y))
 out[cell]=dict(exact=exact,metrics=metrics)
print(json.dumps(out,indent=2))
