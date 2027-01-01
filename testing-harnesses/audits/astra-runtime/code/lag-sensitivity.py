"""Separate expanded-byte drift from unexplained CPU drift.
Fit only baseline rows outside each evaluated block, report untrimmed
residuals. A descriptive decomposition with no causal interpretation.
Use the same vector length, object bytes and arrival schedule per cell."""
from statistics import median
from pathlib import Path
from itertools import combinations
import sys

print('shape spec arms n slopesUSperMB deltaCPUus deltaExpandedMB residualUS residualLower residualUSByBlock')
for path in sys.argv[1:]:
    lines=Path(path).read_text().splitlines()
    assert lines.count('PASS')==1 and lines[-1].startswith('probe=after')
    cells={}
    for line in lines:
        v=dict(x.split('=',1) for x in line.split() if '=' in x)
        if line.startswith('diagnostic='):name=v['diagnostic']
        if line.startswith('block='):
            rows=cells.setdefault(v['spec'],{})
            key=int(v['block']),int(v['mode'])
            assert key not in rows
        if line.startswith('work calls='):expanded=int(v['expanded'])
        if line.startswith('case='):
            assert rows is cells[v['case']]
            rows[key]=(expanded/1e6/int(v['case'].split('/')[-1]),float(v['cpuUSop']))
    for spec,rows in cells.items():
        assert len(rows)==32
        for t,c in [('12','03'),('2','1'),('3','0')]:
            rem=[]
            for i in range(8):
                points=[v for (b,m),v in rows.items() if b!=i and m in (0,3)]
                slopes=[(p-q)/(u-v) for (u,p),(v,q) in combinations(points,2) if u!=v]
                beta=median(slopes) if slopes else 0
                def avg(group,k):
                    return sum(rows[i,int(m)][k] for m in group)/len(group)
                dx,dy=[avg(t,k)-avg(c,k) for k in range(2)]
                rem.append((beta,dy,dx,dy-dx*beta))
            print(name,spec,t+'/'+c,len(rem),*(round(median(a),2) for a in zip(*rem)),
                  sum(r[-1]<0 for r in rem),','.join(str(round(r[-1])) for r in rem))
