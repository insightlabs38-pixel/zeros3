from collections import defaultdict
from pathlib import Path
import sys
g=defaultdict(dict)
for l in Path(sys.argv[1]).read_text().splitlines():
 if 'MA2353 row ' not in l:continue
 d=dict(x.split('=',1) for x in l.partition('MA2353 row ')[2].split())
 k=d['source'],d['kind']
 key=int(d['mode']),int(d['seq'])
 assert key not in g[k] and d['requests']=='48' and d['rep']=='0'
 g[k][key]=d
assert len(g)==4
for k,rows in sorted(g.items()):
 assert set(rows)=={(m,w) for m in range(2) for w in range(65)}
 print(*k)
 for lo in (1,8):
  sums=lambda a:[sum(int(rows[m,w][a]) for w in range(lo,65)) for m in range(2)]
  print(' waves='+str(lo)+'-64',*(a+'='+('/'.join(str(x) for x in sums(a))) for a in ('gets','bytes','alloc','allocs','cpu','wall')))
print('matched=24960')
