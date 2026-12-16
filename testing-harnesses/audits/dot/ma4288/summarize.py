import re,sys
from collections import defaultdict
from statistics import median
rows=defaultdict(dict)
for l in open(sys.argv[1]):
    if 'MA4288 signed' not in l: continue
    x=dict(re.findall(r'(\w+)=([\w.-]+)',l))
    rows[x['fixture']][int(x['arm']),int(x['round'])]=int(x['alloc']),int(x['ns']),int(x['borrows'])
assert len(rows)==3 and all(len(z)==16 for z in rows.values())
print('fixture stock:candidate_alloc stock:candidate_elapsed stock:candidate_borrows elapsed_paired_wins')
for k,z in sorted(rows.items()):
    a,b=([z[j,r] for r in range(8)] for j in range(2))
    print(k,*('%d:%d'%(round(median(x[i] for x in a)),round(median(x[i] for x in b))) for i in range(3)),sum(x[1]>y[1] for x,y in zip(a,b)))
