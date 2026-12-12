from pathlib import Path
from collections import defaultdict
from statistics import median
import sys
g=defaultdict(dict)
for line in Path(sys.argv[1]).read_text().splitlines():
 if 'MA2335 row ' not in line:continue
 d=dict(x.split('=',1) for x in line.partition('MA2335 row ')[2].split())
 k=d['band'],d['kind']
 r,m,w=(int(d[n]) for n in ('rep','mode','wave'))
 assert (r,m,w) not in g[k] and d['requests']=='512'
 assert int(d['raw'])<int(d['entrycharge'])
 assert int(d['actual'])==int(d['resident'])*int(d['entrycharge'])
 if m==1:assert d['actual']==d['used'] and int(d['used'])<=int(d['budget'])
 g[k][r,m,w]=d
assert len(g)==8
for k,rs in sorted(g.items()):
 assert set(rs)=={(r,m,w) for r in range(3) for m in range(3) for w in range(4)}
 print(*k)
 for m in range(3):
  warm=median(sum(int(rs[r,m,w]['loads']) for w in (1,2,3)) for r in range(3))
  last=rs[0,m,3]
  print(' mode',m,'warm loads',warm,'last resident',last['resident'],'used',last['used'],'actual',last['actual'],'budget',last['budget'])
