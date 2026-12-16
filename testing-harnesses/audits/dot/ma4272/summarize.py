from collections import defaultdict
from statistics import median
from sys import argv
import re
rows=defaultdict(dict)
for l in open(argv[1]):
    if 'MA4272 physical' not in l:continue
    x=dict(re.findall(r'(\w+)=(\w+)',l))
    k=int(x['arm']),int(x['round'])
    row=rows[x['placement']]
    assert k not in row
    row[k]=tuple(int(x[i]) for i in ('stat','reads','alloc','ns'))
assert len(rows)==2 and all(len(x)==12 for x in rows.values())
print('placement size_stock:candidate reads_stock:candidate alloc_stock:candidate elapsed_stock:candidate paired_elapsed_wins')
for k,z in sorted(rows.items()):
    a,b=([z[arm,i] for i in range(6)] for arm in range(2))
    print(k, *('%d:%d'%(round(median(x[j] for x in a)),round(median(x[j] for x in b))) for j in range(4)),
      sum(x[3]>y[3] for x,y in zip(a,b)))
