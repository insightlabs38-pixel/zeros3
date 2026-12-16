from collections import defaultdict
from statistics import median
from sys import argv
import re
out=defaultdict(dict)
application={}
for l in open(argv[1]):
    if 'MA4306 dry' in l:
        x=dict(re.findall(r'(\w+)=(\w+)',l))
        row=out[x['mode'],x['temp']]
        k=int(x['round']),int(x['arm'])
        assert k not in row
        row[k]=tuple(int(x[v]) for v in ('allocated','ns','resident','pages')) if 'allocated' in x else tuple(int(x[v]) for v in ('alloc','ns','resident','pages'))
    if 'MA4306 apply' in l:
        x=dict(re.findall(r'(\w+)=(\w+)',l));application[int(x.pop('arm'))]=x
assert len(out)==4 and all(len(z)==8 for z in out.values()) and len(application)==2
print('dry mode page_state stockAlloc:reuseAlloc stockElapsed_ns:reuseElapsed_ns paired_elapsed_wins')
for k,z in sorted(out.items()):
    a,b=([z[i,j] for i in range(4)] for j in range(2))
    assert all(x[2]==(0 if k[1]=='cold' else x[3]) for x in a+b)
    print(*k,*('%d:%d'%(round(median(x[i] for x in a)),round(median(x[i] for x in b))) for i in range(2)),sum(x[1]>y[1] for x,y in zip(a,b)))
for arm,x in sorted(application.items()):
    print('apply',arm,*[f'{k}={v}' for k,v in x.items()])
