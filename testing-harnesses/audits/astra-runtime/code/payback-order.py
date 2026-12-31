"""Compare arm positions, exposure and within-process drift. Warmups
are always three foreground requests at one reader with bypass. Use them
as a noisy block marker, never to rescale a longer or concurrent cell.
No turn is excluded. Splits below are descriptive, not causal."""
from collections import defaultdict
from itertools import permutations
from statistics import median
from pathlib import Path
import sys
groups=defaultdict(lambda:defaultdict(list))
for line in Path(sys.argv[1]).read_text().splitlines():
    v=line.split()
    if v[0]=='set': header=v
    elif v[1].isdigit():
        r=dict(zip(header,v,strict=True))
        groups[r['set']][int(r['block'])].append({k:float(r[k]) for k in header if k not in ('set','case')})
for name,g in groups.items():
    assert set(g)==set(range(6))
    warm=[]
    blocks=[]
    for i in range(6):
        w,*real=g[i]
        assert w['mode']==w['turn']==0 and [r['turn'] for r in real]==[1,2,3]
        warm.append(w)
        blocks.append({int(r['mode']):r for r in real})
    assert set(map(tuple,blocks))==set(permutations(range(3)))
    for k in ('cpuUSop','packBop','decoded','fraction'):
        print(name,'marker',k,*(r[k] for r in warm))
    for k in ('direct','hit','slower','unseeded','avoid','demote','recover','peer','stale'):
        print(name,'total',k,int(sum(b[2][k] for b in blocks)))
    for a,b in [(2,1),(2,0),(1,0)]:
        for k in ('cpuUSop','fgFinish','long-hist4_p99','tiny_p99','decoded','packBop','hash'):
            if not all(x[b][k]>0 for x in blocks):continue
            # Equal counts per position and per relative order.
            vals=[x[a][k]/x[b][k] for x in blocks]
            first=[x[a]['turn']<x[b]['turn'] for x in blocks]
            slow=sorted(range(6),key=lambda i:warm[i]['cpuUSop'])[3:]
            def split(mask):
                assert sum(mask)==3
                return '/'.join('%.3f'%median(v for v,m in zip(vals,mask) if m==side) for side in (True,False))
            print(name,f'{a}/{b}',k,'median',round(median(vals),3),'lower',sum(v<1 for v in vals),
                  'first/last',split(first),'slow/fast',split([i in slow for i in range(6)]))
