from collections import defaultdict
from pathlib import Path
from statistics import median
import re,sys
d=Path(sys.argv[1])
core,serve=defaultdict(dict),defaultdict(dict)
for l in (d/'focus.log').read_text().splitlines():
    if 'MA4286 direct' not in l:continue
    x=dict(re.findall(r'(\w+)=([\w.-]+)',l))
    k=int(x['round']),int(x['arm'])
    assert k not in core[x['name']]
    core[x['name']][k]=int(x['alloc']),int(x['ns'])
for r in range(1,4):
    for a in range(4):
        p=d/f'r{r}-m{a}.log'
        n=0
        for l in p.read_text().splitlines():
            if 'MA4254 replay ' not in l:continue
            x=dict(re.findall(r'(\w+)=([\w.-]+)',l))
            k=tuple(x[i] for i in ('family','cache','workers','width'))
            assert (r,a) not in serve[k]
            serve[k][r,a]=tuple(int(x[i]) for i in ('alloc_bytes','cpu_ns','elapsed_ns','requests'))
            n+=1
        assert n==44
assert len(core)==5 and all(len(z)==24 for z in core.values())
assert len(serve)==44 and all(len(z)==12 for z in serve.values())
def compose(row,rounds,fields):
    return [tuple(round(median(row[r,a][i] for r in rounds)) for a in range(4)) for i in range(fields)]
def fmt(*tt):
    return ' '.join(':'.join(map(str,t)) for t in tt)
print('arms=stock:into:view:both')
print('direct name alloc elapsed_ns')
for k,row in sorted(core.items()):
    print(k,fmt(*compose(row,range(6),2)))
print('family cache workers width n allocated_bytes cpu_ns elapsed_ns pair_cpu_wins_into:view:both')
ag=defaultdict(list)
for k,row in sorted(serve.items()):
    counts={v[3] for v in row.values()};assert len(counts)==1
    vals=compose(row,range(1,4),3)
    wins=tuple(sum(row[r,a][1]<row[r,0][1] for r in range(1,4)) for a in (1,2,3))
    print(*k,counts.pop(),fmt(*vals,wins))
    ag[k[0],k[-1]].append((tuple(v[3]/v[0]-1 for v in vals),wins))
for k,vs in sorted(ag.items()):
    print('group both',*k, len(vs),'wins',sum(w[-1] for _,w in vs),'alloc:CPU:elapsed minimum median maximum',
           *(':'.join(f'{x:.1%}' for x in (min(a),median(a),max(a))) for a in zip(*(t for t,_ in vs))))
