"""Quantify use after a cold cache reset. Count real lowerings by byte
volume, completed ranges by direct cache dispatch, and bytes submitted
to admission from new, verified full blocks. Side clients share counters
in mixed turns. Do not pool timing across signed processes."""
from pathlib import Path
from statistics import median
from collections import defaultdict
import sys
fields='covers waiting crossed late early offered suffix replaced materialized wire Evictions used'.split()
groups=defaultdict(list)
for line in Path(sys.argv[1]).read_text().splitlines():
    v=line.split()
    if v[2:4]==['turn','mode']:
        header=v[2:]
    elif len(v)>3 and v[2].isdigit():
        row=dict(zip(header,map(float,v[2:]),strict=True))
        if row['turn']>=3:groups[v[0],v[1]].append(row)
assert {g for g,s in groups}=={'held','alone','compiler','locale'} and len(groups)==12
for (g,s),rows in groups.items():
    assert len(rows)==18
    print(g,s,'mode','x100=per100GET','MiB=per100GET','usedMiB=end',*fields)
    for m in range(3):
        arm=[r for r in rows if r['mode']==m]
        assert len(arm)==6
        def scale(k):
            if k=='used':return 1/2**20
            if k in ['offered','suffix','replaced','materialized','wire']:return 100/2**20
            return 100
        print(g,s,m,*[round(scale(k)*median(r[k] for r in arm),3) for k in fields])
    for k in ['materialized','cpuUSop','p99','heapBop','MBs']:
        for ctl in (0,1):
            pairs=[sorted(rows[i:i+3],key=lambda r:r['mode']) for i in range(0,18,3)]
            if min(p[ctl][k] for p in pairs)<=0:continue
            x=[p[2][k]/p[ctl][k] for p in pairs]
            loo=[median(x[:i]+x[i+1:]) for i in range(6)]
            print(g,s,'2/'+str(ctl),k,'median',round(median(x),3),'lower',sum(v<1 for v in x),'leaveOneBlockOut',round(min(loo),3),round(max(loo),3))
