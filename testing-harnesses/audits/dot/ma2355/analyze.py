from pathlib import Path
from collections import defaultdict
from statistics import median
import sys
g=defaultdict(dict)
for l in Path(sys.argv[1]).read_text().splitlines():
 if 'MA2355 census ' in l:print(l.partition('MA2355 census ')[2])
 if 'MA2355 row ' not in l:continue
 d=dict(x.split('=',1) for x in l.partition('MA2355 row ')[2].split())
 k=int(d['rep']),int(d['mode'])
 assert k not in g[d['fixture']] and d['rounds']=='12'
 g[d['fixture']][k]=d
assert len(g)==3
for k,v in sorted(g.items()):
 assert len(v)==35
 for m in (2,1,3,4):
  ratios=[median(int(v[r,m]['cpu'])/int(v[r,b]['cpu']) for r in range(7)) for b in (0,2)]
  print(k,m,*[f'{p:.3f}' for p in ratios])
