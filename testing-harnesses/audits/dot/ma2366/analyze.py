from collections import defaultdict
from pathlib import Path
from statistics import median
import sys
g=defaultdict(dict)
for l in Path(sys.argv[1]).read_text().splitlines():
 if 'MA2366 row ' not in l:continue
 d=dict(x.split('=') for x in l.split('MA2366 row ')[1].split());p=int(d['rep']),int(d['mode'])
 assert p not in g[d['persisted']] and d['rounds']=='4'
 g[d['persisted']][p]=d
assert set(g)=={'true','false'}
for k,v in sorted(g.items()):
 assert set(v)=={(r,m) for r in range(7) for m in range(2)}
 print('persisted='+k,*(a+'='+f'{median(int(v[r,1][a])/int(v[r,0][a]) for r in range(7)):.3f}' for a in ('cpu','alloc','allocs')))
