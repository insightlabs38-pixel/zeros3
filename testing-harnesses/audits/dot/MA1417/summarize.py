from collections import defaultdict
from statistics import median
import sys
groups=defaultdict(dict)
for line in open(sys.argv[1]):
    if ' MA1417 shape=' not in line: continue
    row=dict(x.split('=',1) for x in line.split(' MA1417 ',1)[1].split())
    groups[row['shape']][int(row['pair']),int(row['mode'])]=row
assert len(groups)==3
for shape,group in sorted(groups.items()):
    assert len(group)==14
    for k in ('candidates','read'):
        assert len({v[k] for v in group.values()})==1
    md=lambda m,k: median(int(group[i,m][k]) for i in range(7))
    wins=lambda k: sum(int(group[i,1][k]) < int(group[i,0][k]) for i in range(7))
    print(shape,group[0,0]['candidates'],'packs',group[0,0]['read'],'bytes',
        f"alloc {md(0,'alloc')}->{md(1,'alloc')} wins {wins('alloc')}/7",
        f"wall_ns {md(0,'ns')}->{md(1,'ns')} wins {wins('ns')}/7")
