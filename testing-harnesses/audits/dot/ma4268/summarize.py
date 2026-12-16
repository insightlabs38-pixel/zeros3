#!/usr/bin/env python3
"""Summarize all three rotated signed trials at fixed store identity."""
from pathlib import Path
from statistics import median
import sys
r=Path(sys.argv[1])
arms=('stock','carry','tail128','tail256')
calls,heap={},{}
for j in (1,2,3):
    for a in arms:
        seen={'replay':0,'retain':0}
        for l in (r/f"r{j}-{a}.log").read_text().splitlines():
            for tag,tab,keys,values in (
                ('replay',calls,('family','cache','workers','width'),('cpu_ns','elapsed_ns','alloc_bytes','alloc_count','requests')),
                ('retain',heap,('family','cache','workers'),('live_heap_delta',)),
            ):
                pre=f'MA4254 {tag} '
                if pre not in l:continue
                seen[tag]+=1
                x=dict(x.split('=',1) for x in l.split(pre,1)[1].split())
                m=tab.setdefault(tuple(x[k] for k in keys),{})
                assert (j,a) not in m
                m[j,a]=tuple(int(x[k]) for k in values)
        assert seen=={'replay':44,'retain':12}
print('all measurements in order stock:carry:tail128:tail256')
print('family cache parallel width requests CPU_ns elapsed_ns allocB allocCount paired_CPU_wins_vs_stock')
for k,z in sorted(calls.items()):
    nr={v[4] for v in z.values()}
    assert len(nr)==1 and len(z)==12
    m=[tuple(round(median(z[j,a][i] for j in (1,2,3))) for a in arms) for i in range(4)]
    wins=[sum(z[j,a][0]<z[j,'stock'][0] for j in (1,2,3)) for a in arms[1:]]
    print(*k,nr.pop(),*(':'.join(map(str,row)) for row in m),':'.join(map(str,wins)))
print('family cache parallel live prior to first write (median by arm); paired extra across rounds for each candidate')
for k,z in sorted(heap.items()):
    absolute=[round(median(z[j,a][0] for j in (1,2,3))) for a in arms]
    extra=[tuple(z[j,a][0]-z[j,'stock'][0] for j in (1,2,3)) for a in arms[1:]]
    print(*k,':'.join(map(str,absolute)),*(':'.join(map(str,s)) for s in extra))
print('relative medians: change versus stock (minimum,median,maximum) across all matching cells')
for w in ('4096','131072','524288','whole'):
    selected=[v for k,v in calls.items() if (k[-1]==w if w!='whole' else int(k[-1])>524288)]
    for a in arms[1:]:
        row=[]
        for i in range(3):
            f=[median(v[j,a][i] for j in (1,2,3))/max(1,median(v[j,'stock'][i] for j in (1,2,3)))-1
               for v in selected]
            row.append(':'.join(f'{x:.1%}' for x in (min(f),median(f),max(f))))
        print(w,len(selected),a,*row)
