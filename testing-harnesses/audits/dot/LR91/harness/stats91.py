from pathlib import Path
from statistics import median
import sys

d=Path(sys.argv[1])
stats={}
for l in (d/'matrix.log').read_text().splitlines():
    if l.startswith('QUANTUM91\t'):
        _,shape,delay,rep,q,*r=l.split('\t')
        key=shape,int(delay),int(rep),int(q)
        assert key not in stats
        stats[key]=tuple(map(int,r))
assert len(stats)==72,len(stats)
print("shape added_ms buffer_KiB packs restored_B median_ms paired_t/base heap_B total_GETs fetched_B max_range_B")
for shape in ('many','few'):
    for delay in (0,9):
        a=[stats[shape,delay,j,0] for j in range(3)]
        for q in (0,32768,131072,262144,524288,1048576):
            b=[stats[shape,delay,j,q] for j in range(3)]
            n,restored,ns,alloc,get,wire,maxrange=map(median,zip(*b))
            assert {x[:2] for x in a+b}=={(n,restored)}
            assert {x[5] for x in a+b}=={wire}
            assert len({x[4] for x in b})==1
            print(shape,delay,q//1024,int(n),int(restored),f'{ns/1e6:.2f}',
                  f'{median(y[2]/x[2] for x,y in zip(a,b)):.3f}',int(alloc),int(get),int(wire),int(maxrange))
