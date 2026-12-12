from pathlib import Path
from collections import defaultdict
from statistics import median
import sys
g=defaultdict(dict)
for l in Path(sys.argv[1]).read_text().splitlines():
 if 'MA2382 row ' not in l:continue
 d=dict(x.split('=') for x in l.split('MA2382 row ')[1].split())
 k=(d['family'],d['limit']);i=(int(d['rep']),int(d['mode']))
 assert i not in g[k]
 g[k][i]=d
assert len(g)==4
for k,r in sorted(g.items()):
 assert set(r)=={(rep,mode) for rep in range(3) for mode in range(4)}
 assert len({d['sha'] for d in r.values()})==1
 print(*k,'digest='+r[0,0]['sha'])
 for m in (0,2,1,3):
  ratios=lambda f:'/'.join(f'{median(int(r[i,m][f])/int(r[i,b][f]) for i in range(3)):.3f}' for b in (0,2))
  print(m,'cpu='+ratios('cpu'),'peakRSS='+ratios('peakRSS'),'forced_sites='+str(median(int(r[i,m]['forced']) for i in range(3))))
