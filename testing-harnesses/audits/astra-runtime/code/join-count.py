"""Report measured reuse by lifetime, including speculation. Compare
record counts to successful output fetches separately from payload.
The same reader can hit a prior copy in its current window."""
import sys
from pathlib import Path
print('set arm case records eligible flight live reusePctEligible skippedLogicalBop observedPackBop cpuUSop')
for p in sys.argv[1:]:
    arm=None
    for line in Path(p).read_text().splitlines():
        v=dict(x.split('=',1) for x in line.split() if '=' in x)
        if line.startswith('arm='):
            assert arm is None
            arm=v
        if line.startswith('join='):
            mode=v
        if line.startswith('decode='):
            decoded=v
        if line.startswith('case='):
            assert mode['arm']==arm['arm'] and mode['join']==v['case']==decoded['decode']
            n=int(v['case'].split('/')[-1])
            m,j,l=map(int,[mode['eligible'],mode['joined'],mode['active']])
            assert j+l==int(decoded['copies']) and j+l<=m
            if arm['arm'] in ('off','live'):assert j==0
            if arm['arm'] in ('off','flight'):assert l==0
            print(arm['set'],arm['arm'],v['case'],decoded['records'],m,j,l,round(100*(j+l)/m,1) if m else '-',
                  round(int(decoded['avoidedB'])/n),v['packBop'],v['cpuUSop'])
        if line=='PASS':
            assert arm
            arm=None
    assert arm is None
