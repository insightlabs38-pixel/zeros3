"""Summarize accepted feedback, rejected samples, full work and CPU.
No division of process time among requests. Direct and hit microseconds
are measured inside the reader only, unlike total CPU or end-to-end delay.
Side work can enter the cost counters. Keep every block."""
from collections import defaultdict
from pathlib import Path
from statistics import median
import sys
groups=defaultdict(dict)
for line in Path(sys.argv[1]).read_text().splitlines():
    v=line.split()
    if v[0]=='set':
        fields=v
        continue
    if not v[1].isdigit() or v[2]=='0':continue
    r=dict(zip(fields,v,strict=True))
    k=(r['set'],r['case'])
    key=(int(r['block']),int(r['mode']))
    assert key not in groups[k]
    groups[k][key]={j:float(r[j]) for j in fields[5:]}
assert groups
for (g,spec),a in groups.items():
    assert set(a)=={(b,m) for b in range(6) for m in range(3)}
    counters='direct hit stale unseeded slower avoid demote recover peer'.split()
    print(g,spec,'feedback',*counters,'directUS hitUS')
    for b in range(6):
        r=a[b,2]
        print(g,spec,b,*(int(r[k]) for k in counters),
              *(round(r[k+'US'],2) if r[k] else '-' for k in ('direct','hit')))
    for m in [0,1,2]:
        v=[a[b,m] for b in range(6)]
        keys='fgFinish cpuUSop decoded displaced hash packBop p99 long-hist4_p99 tiny_p99 fraction'.split()
        print(g,spec,'mode',m,*(k+'='+str(round(median(t[k] for t in v),3)) for k in keys))
    for m in (0,1):
        for k in ('cpuUSop','fgFinish','decoded','hash','long-hist4_p99','tiny_p99'):
            x=[a[b,2][k]-a[b,m][k] for b in range(6)]
            leave=[median(x[:i]+x[i+1:]) for i in range(6)]
            print(g,spec,'2-'+str(m),k,'delta',round(median(x),3),'lower',sum(y<0 for y in x),
                  'omit1',round(min(leave),3),round(max(leave),3))
