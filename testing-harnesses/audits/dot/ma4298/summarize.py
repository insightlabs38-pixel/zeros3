from statistics import median
from collections import defaultdict
from sys import argv
import re
rows=defaultdict(dict)
for l in open(argv[1]):
    if 'MA4298 heap' not in l:continue
    x=dict(re.findall(r'(\w+)=([\w.-]+)',l))
    k=x['shape'],x['budget']
    z=rows[k]
    r=int(x['arm']),int(x['round'])
    assert r not in z
    z[r]=tuple(int(x[i]) for i in ('roots','hits','charge','nominal_offsets','retained'))
assert len(rows)==8 and all(len(z)==8 for z in rows.values())
print('shape budget roots_stock:packed hits_stock:packed charge_stock:packed offsets_stock:packed heap_stock:packed')
for k,z in sorted(rows.items()):
    fields=[tuple(round(median(z[a,r][i] for r in range(4))) for a in range(2)) for i in range(5)]
    print(*k,*('%d:%d' % v for v in fields))
