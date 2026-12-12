from pathlib import Path
from statistics import median
from collections import defaultdict
import sys
g=defaultdict(dict)
for line in Path(sys.argv[1]).read_text().splitlines():
 if 'MA2359 row ' not in line:continue
 d=dict(x.split('=') for x in line.partition('MA2359 row ')[2].split())
 k=d['persisted'],int(d['manifests'])
 rs=g[k];p=int(d['rep']),int(d['mode'])
 assert p not in rs and int(d['rounds'])==4
 rs[p]=d
assert len(g)==8
for k,d in sorted(g.items()):
 assert set(d)=={(r,m) for r in range(5) for m in range(5)}
 assert len({(a['runs'],a['kept']) for a in d.values()})==1
 print(*k,'kept='+d[0,0]['kept'],'runs='+d[0,0]['runs'])
 for m in (0,2,1,3,4):
  ratio=[]
  for f in ('cpu','alloc','allocs'):
   a=[int(d[r,m][f]) for r in range(5)]
   ratio.append(f+'='+'/'.join(f'{median(v/int(d[r,b][f]) for r,v in enumerate(a)):.3f}' for b in (0,2)))
  cpu=[int(d[r,m]['cpu'])/4e6 for r in range(5)]
  print(' mode',m,*ratio,'median_ms='+f'{median(cpu):.3f}','max_ms='+f'{max(cpu):.3f}')
