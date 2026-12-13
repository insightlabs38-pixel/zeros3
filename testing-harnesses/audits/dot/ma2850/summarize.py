from pathlib import Path
from statistics import median
import json,re,sys
m={}
for l in Path(sys.argv[1]).read_text().splitlines():
 if 'MA2850 rows=' not in l:continue
 r=dict(re.findall(r'(\w+)=([\w-]+)',l));k=r['arm'],int(r['pair']);assert k not in m;m[k]=r
assert set(m)=={(x,i) for x in ('stock','placebo','column') for i in range(6)}
e={}
for f in ('rows','publishes','added','exact','signed'):
 x={r[f] for r in m.values()};assert len(x)==1;e[f]=x.pop()
r={}
for a in ('placebo','column'):
 r[a]={}
 for f in ('alloc','cpu','wall'):
  x,y=([int(m[z,i][f]) for i in range(6)] for z in ('stock',a))
  r[a][f]=dict(owner=x,trial=y,ratio=median(b/a for a,b in zip(x,y)),wins=sum(b<a for a,b in zip(x,y)),stock_median=median(x),trial_median=median(y))
print(json.dumps(dict(exact=e,metrics=r),indent=2))
