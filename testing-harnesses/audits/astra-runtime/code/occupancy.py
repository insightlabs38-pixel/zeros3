"""Describe whole-process CPU use at matched request counts. Includes
clients and background, not a count of useful decoder threads. A lower
busy fraction can arise from less work, preemption, blocking or all three.
No clock correction, no cells removed except declared warmups."""
from statistics import geometric_mean as gm
from pathlib import Path
import sys
for path in sys.argv[1:]:
    lines=Path(path).read_text().splitlines()
    assert lines.count('PASS')==1
    group=lines[0].split('=')[1]
    blocks=[{} for _ in range(5)]
    for line in lines:
        v=dict(t.split('=',1) for t in line.split() if '=' in t)
        if line.startswith('block='):
            arm=v['arm']
            row={}
            blocks[int(v['block'])][arm]=row
            side=pending=0
        if line.startswith('ticks='):
            row.update(steal=100*int(v['steal'])/int(v['ticks']),roll=int(v['roll']))
        if line.startswith('periods='):
            row['throttle']=100*int(v['throttled'])/max(1,int(v['periods']))
        if line.startswith('paced='):
            side+=int(v['completed'])
            pending+=int(v['outstanding'])
        if line.startswith('case='):
            n=int(v['case'].split('/')[-1])
            ms=float(v['wallMS'])
            cpu=float(v['cpuUSop'])/1000
            row.update(cores=cpu*n/ms,msop=cpu,rate=float(v['MBs']),sidePerSec=side*1000/ms,pending=pending)
            row['roll']/=n
    assert all(set(b)==set(blocks[0]) and len(b)==4 for b in blocks)
    print('set arm cores min max coresRatio lowerCores CPUms ratio rateRatio rollsPerOp stealPct throttlePct sidePerSec pending')
    for arm in blocks[0]:
        def values(k):return [b[arm][k] for b in blocks[1:]]
        def rel(k):return [b[arm][k]/b['BR'][k] for b in blocks[1:]]
        c=values('cores')
        # Same logical work in each block, modulo reported rate precision.
        for r,x,y in zip(rel('rate'),rel('cores'),rel('msop')):
            assert abs(r*y/x-1)<.01
        print(group,arm,*[f'{v:.4g}' for v in (gm(c),min(c),max(c),gm(rel('cores')),sum(x<1 for x in rel('cores')),gm(values('msop')),gm(rel('msop')),gm(rel('rate')),*[sum(values(k))/4 for k in ('roll','steal','throttle','sidePerSec')],sum(values('pending')))])
