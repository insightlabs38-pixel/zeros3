from collections import defaultdict
from statistics import median
import sys

groups=defaultdict(dict)
for line in open(sys.argv[1]):
    if ' MA1420 v=' not in line: continue
    x=dict(field.split('=',1) for field in line.split(' MA1420 ',1)[1].split())
    group=groups[int(x['v']),int(x['n']),int(x['w'])]
    key=int(x['mode']),int(x['pair'])
    assert key not in group
    group[key]=x
assert len(groups)==12
for (v,n,w),g in sorted(groups.items()):
    assert len(g)==10
    assert len({x['pack_bytes'] for x in g.values()})==1
    print(f'v{v} rows={n} record_bytes={w}')
    for k in ('index_alloc','index_finish_ns','build_and_finish_ns','body_ns','drained_ns'):
        a=[int(g[0,i][k]) for i in range(5)]
        b=[int(g[1,i][k]) for i in range(5)]
        print(f'  {k}: {median(a)} -> {median(b)}, faster/smaller {sum(y<x for x,y in zip(a,b))}/5')
