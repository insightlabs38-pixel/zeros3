import json,re,sys
from statistics import median
from collections import defaultdict
from pathlib import Path
d=defaultdict(dict)
for name in sys.argv[1:]:
 for l in Path(name).read_text().splitlines():
    if 'MA2848 shape=' not in l:continue
    r=dict(re.findall(r'(\w+)=([\w-]+)',l));k=r['arm'],int(r['pair'])
    assert k not in d[r['shape']]
    d[r['shape']][k]=r
assert set(d)=={'tiny','mid','dense-miss','dense-mixed','dense-hit'}
out={}
for k,m in sorted(d.items()):
 assert set(m)=={(a,i) for a in ('stock','sig','map') for i in range(6)}
 exact={}
 for f in ('rows','hits','probes'):
  v={r[f] for r in m.values()};assert len(v)==1;exact[f]=v.pop()
 ms={}
 for a in ('sig','map'):
  ms[a]={}
  for f in ('cpu','build','memory','alloc'):
   x,y=([int(m[z,i][f]) for i in range(6)] for z in ('stock',a))
   ms[a][f]=dict(stock=x,trial=y,ratio=median(b/a for a,b in zip(x,y)) if min(x)>0 else None,
                    wins=sum(b<a for a,b in zip(x,y)),stock_median=median(x),trial_median=median(y))
  saved=[(int(m['stock',i]['cpu'])-int(m[a,i]['cpu']))/int(exact['probes']) for i in range(6)]
  pairs=[int(m[a,i]['build'])/s for i,s in enumerate(saved) if s>0]
  ms[a]['break_even_queries']=median(pairs) if pairs else None
 out[k]=dict(exact=exact,metrics=ms)
print(json.dumps(out,indent=2))
