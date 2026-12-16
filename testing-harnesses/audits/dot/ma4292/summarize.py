from collections import defaultdict
from statistics import median
from sys import argv
import re
d=defaultdict(dict)
for l in open(argv[1]):
    if 'MA4292 listing' not in l:continue
    x=dict(re.findall(r'(\w+)=(\w+)',l))
    row=d[x['placement'],x['cache']]
    k=int(x['arm']),int(x['round'])
    assert k not in row
    row[k]=[int(x[b]) for b in ('acquires','alloc','cpu_ns','wall_ns')]
assert len(d)==10 and all(len(x)==24 for x in d.values())
print('arms stock:FD:scratch:both; placement cache acquires allocated_B CPU_ns wall_ns paired_CPU_wins_vs_stock')
for k,z in sorted(d.items()):
    print(*k,*(':'.join(str(round(median(z[a,j][i] for j in range(6)))) for a in range(4)) for i in range(4)),
          ':'.join(str(sum(z[a,j][2]<z[0,j][2] for j in range(6))) for a in (1,2,3)))
