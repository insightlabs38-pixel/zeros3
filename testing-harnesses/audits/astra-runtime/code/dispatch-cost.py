"""Matched routing experiments, per foreground request. Warmups excluded.
Use the repeated upstream arm to gauge within-arm drift across blocks.
That is a descriptive comparison, not an independent reference run.
Report absolute deltas as well as ratios, including zero work."""
from pathlib import Path
from collections import defaultdict
from statistics import median
from itertools import permutations
import sys

groups=defaultdict(dict)
for line in Path(sys.argv[1]).read_text().splitlines():
    p=line.split()
    if p[2]=='turn':
        header=p[2:]
        continue
    if len(p)<4 or not p[2].isdigit():continue
    if int(p[2])<3:continue
    r=dict(zip(header,map(float,p[2:]),strict=True))
    g=groups[p[0],p[1]]
    i=int(r['turn'])
    assert i not in g
    g[i]=r
assert groups
for (kind,spec),turn in groups.items():
    assert set(turn)==set(range(3,21))
    blocks=[{int(turn[k]['mode']):turn[k] for k in range(i,i+3)} for i in range(3,21,3)]
    assert {tuple(x) for x in blocks}==set(permutations(range(3)))
    def emit(*values):
        print(kind,spec,*(round(v,4) if isinstance(v,float) else v for v in values))
    for m in range(3):
        fields='inline demandB overlap withheld pressure materialized consumed routed denied opened claimed launched started taken discarded produced used waitUS pages forward reserved immediateCalls drainedCalls taskBytes expanded logical charged'.split()
        if 'demandB' in turn[3]:fields.insert(0,'pipeline')
        emit(m,'perGET',*(f'{k}={median(b[m][k] for b in blocks):.3f}' for k in fields if k in turn[3]))
    for k in 'cpuUSop first95 p99 packBop preads expanded logical taskBytes charged fgFinish side99 tiny99'.split():
        if k not in turn[3]:continue
        for ctl in (0,1):
            x=[b[ctl][k] for b in blocks]
            y=[b[2][k] for b in blocks]
            diff=[a-b for a,b in zip(y,x)]
            if not any(diff):continue
            drifts=[abs(a-b) for a,b in zip(x[::2],x[1::2])]
            omit=[median(diff[:i]+diff[i+1:]) for i in range(6)]
            emit(f'2-{ctl}',k,'delta',median(diff),'omit1',min(omit),max(omit),
                 'lower',sum(v<0 for v in diff),'ctlInterblockAbs',median(drifts),
                 'trialFirst',median(d for d,b in zip(diff,blocks) if b[2]['turn']<b[ctl]['turn']),
                 'trialLast',median(d for d,b in zip(diff,blocks) if b[2]['turn']>b[ctl]['turn']))
