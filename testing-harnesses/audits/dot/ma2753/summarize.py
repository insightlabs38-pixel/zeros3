from collections import defaultdict
from pathlib import Path
from statistics import median
import sys,json
def rows(src,kind):
 d=defaultdict(dict)
 for l in Path(src).read_text().splitlines():
  if kind not in l:continue
  r=dict(x.split('=',1) for x in l.split(kind,1)[1].split())
  g=r.get('live_share','healthy')
  r['live_share']=g
  a=r.get('arm',r.get('mode'))
  key=g,int(r['pair'])
  assert a not in d[key]
  d[key][a]=r
 return d
hist=rows(sys.argv[1],'MA2753 ')
healthy=rows(sys.argv[2],'MA2753 healthy ')
hist.update(healthy)
out={}
for g,n,arms in [('10',8,['stock','pointers','ids','ids-guard']),('62',8,['stock','pointers','ids','ids-guard']),('healthy',6,['stock','pointers','ids'])]:
 r=[hist[g,i] for i in range(n)]
 exact=None
 for p in r:
  assert set(p)==set(arms)
  for v in p.values():
   ex={k:v[k] for k in ('groups','copied','bytes','retired','sha256') if k in v}
   if exact is None:exact=ex
   assert ex==exact
 t={'exact':exact}
 for a in arms[1:]:
  t[a]={}
  for k in ('elapsed_ns','cpu_ns','alloc','select_ns'):
   x=[int(p['stock'][k]) for p in r]; y=[int(p[a][k]) for p in r]
   q=[b/a for a,b in zip(x,y)]
   t[a][k]=dict(stock=median(x),other=median(y),ratio=median(q),wins=sum(z<1 for z in q),losses=sum(z>1 for z in q))
 out[g]=t
print(json.dumps(out,sort_keys=True,indent=2))
