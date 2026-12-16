from statistics import median
from collections import defaultdict
from sys import argv
import re
rows=defaultdict(dict)
for line in open(argv[1]):
    if 'MA4284 trial' not in line:continue
    data=dict(re.findall(r'(\w+)=([\w.-]+)',line))
    row=rows[data['fixture'],data['class']]
    k=int(data['arm']),int(data['round'])
    assert k not in row
    row[k]=tuple(int(data[j]) for j in ('alloc','ns','loops'))
assert len(rows)==12 and all(len(x)==12 for x in rows.values())
print('fixture class loops stock_alloc candidate_alloc stock_ns candidate_ns paired_elapsed_wins')
for k,v in sorted(rows.items()):
    a,b=([v[arm,i] for i in range(6)] for arm in range(2))
    loops={x[2] for x in a+b}
    assert len(loops)==1
    print(*k,loops.pop(),round(median(x[0] for x in a)),round(median(x[0] for x in b)),
          round(median(x[1] for x in a)),round(median(x[1] for x in b)),sum(x[1]>y[1] for x,y in zip(a,b)))
