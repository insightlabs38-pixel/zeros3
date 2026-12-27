"""Cumulative occupancy, per-cell activity and physical traffic.
SpanHits counts native events with variable granularity, not bytes.
Separate the first touch from the repeated read in a cold process."""
from pathlib import Path
import re,sys
print("set arm ordinal case spanHits spanKept evictions residentB budgetB allocBop packBop preads diskR cpuUSop MBs")
for path in sys.argv[1:]:
    arm=None
    stats=None
    for line in Path(path).read_text().splitlines():
        if line.startswith('cache='):
            assert arm and stats is None
            stats={k:int(v) for k,v in re.findall(r'(\w+):(\d+)',line)}
            assert 0<=stats['Bytes']<=stats['Budget'] and not stats['Corrupt']
        v=dict(p.split('=',1) for p in line.split() if '=' in p)
        if line.startswith('arm='):
            assert arm is None
            arm=v
            j=0
            prev=dict.fromkeys(['SpanHits','SpanKept','Evictions'],0)
        elif line.startswith('cumulative '):
            assert int(v['collecting'])==0
        elif line.startswith('case='):
            assert stats and arm
            j+=1
            traced=arm['NOTRACE']=='0'
            delta=[stats[k]-prev[k] for k in ('SpanHits','SpanKept','Evictions')]
            assert min(delta)>=0
            print(arm['set'],arm['arm'],j,v['case'],*delta,stats['Bytes'],stats['Budget'],v['heapBop'],
                  *(v[k] if traced else '-' for k in ['packBop','preads']),v['diskR'],v['cpuUSop'],v['MBs'])
            prev=stats
            stats=None
        elif line=='PASS':
            assert arm and j and stats is None
            arm=None
    assert arm is None
