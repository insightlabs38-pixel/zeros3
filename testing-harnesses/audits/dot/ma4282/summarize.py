from statistics import median
from collections import defaultdict
from sys import argv
import re
rows=defaultdict(dict)
for l in open(argv[1]):
    if 'MA4282 signed' in l: form='signed'
    elif 'MA4282 direct' in l: form='direct'
    else: continue
    d=dict(re.findall(r'(\w+)=(\w+)',l))
    k=(form,d['cols'],d.get('cache','-'),d['group'],d.get('workers','-'))
    slot=int(d['arm']),int(d['round'])
    row=rows[k]
    assert slot not in row
    row[slot]=[int(d[x]) for x in ('cpu_ns','wall_ns','alloc','calls','n')]
    if form=='signed':
        assert int(d['typed'])==(0 if d['group']=='whole' else int(d['n']))
assert len(rows)==34 and all(len(v)==12 for v in rows.values())
agg=defaultdict(list)
print('panel columns cache group workers CPU_ns_old:new wall_ns_old:new alloc_old:new calls_old:new CPU_paired_win')
for k,z in sorted(rows.items()):
    a,b=([z[j,i] for i in range(6)] for j in range(2))
    old,new=([median(x[i] for x in arm) for i in range(4)] for arm in (a,b))
    wins=sum(x[0]>y[0] for x,y in zip(a,b))
    print(*k,*('%d:%d'%(round(p),round(q)) for p,q in zip(old,new)),wins)
    agg[k[0],k[3]].append(([q/p-1 for p,q in zip(old,new)],wins))
for k,v in sorted(agg.items()):
    print('group',*k,'cells',len(v),'pairs_won',sum(w for _,w in v),'min:med:max',
          *(':'.join(f'{a:.1%}' for a in (min(x),median(x),max(x))) for x in zip(*(d for d,_ in v))))
