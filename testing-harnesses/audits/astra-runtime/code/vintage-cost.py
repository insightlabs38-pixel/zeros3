"""Separate fresh work, coverage and retention from timing in DGI.
Discard the first triplet. Side requests run at fixed intervals over
variable durations. Do not normalize a completion into a CPU cost."""
from pathlib import Path
from statistics import median
from collections import defaultdict
import re,sys

def compare(path):
    lines=Path(path).read_text().splitlines()
    assert lines.count('PASS')==1 and lines[-1].startswith('probe=after')
    groups=defaultdict(list)
    for line in lines:
        v=dict(w.split('=',1) for w in line.split() if '=' in w)
        if line.startswith('diagnostic='):
            group=v['diagnostic']
        elif line.startswith('turn='):
            row=dict(mode=int(v['mode']),turn=int(v['turn']),side=0,scheduled=0)
        elif line.startswith(('work ','periods=','gcRuns=')):
            row.update({k:int(x) for k,x in v.items()})
        elif line.startswith('cache='):
            row['resident']=int(re.search(r'Bytes:(\d+)',line)[1])
        elif line.startswith('paced='):
            row['side']+=int(v['completed'])
            row['scheduled']+=int(v['scheduled'])
        elif line.startswith('case='):
            n=int(v['case'].split('/')[-1])
            row.update({k:float(v[k]) for k in 'heapBop cpuUSop wallMS p99 diskR diskW packBop'.split()})
            row['decoded']=(row['expanded']+row['fullDecoded'])/n
            row['wire']=(row['seekWire']+row['fullWire'])/n
            assert 0<=row['covers']<=n and row['failed']==0
            assert 0<=row['admitted']<=row['attempted']
            assert row['mode']==2 or row['admitted']==0
            groups[v['case']].append(row)
    for spec,rows in groups.items():
        assert [r['turn'] for r in rows]==list(range(21))
        assert ''.join(str(r['mode']) for r in rows)=='012012120201210102021'
        fields='covers plans derived attempted admitted resident total decoded wire side scheduled gcRuns gcPauseUS throttledUS cpuUSop wallMS p99 heapBop packBop diskR diskW'.split()
        print(group,spec,'mode',*fields)
        for m in range(3):
            print(group,spec,m,*(round(median(r[k] for r in rows[3:] if r['mode']==m),2) for k in fields))
        for i in range(3,21,3):
            _,a,b=sorted(rows[i:i+3],key=lambda r:r['mode'])
            print(group,spec,i//3,'DG-CS',*(round(b[k]-a[k],2) for k in fields))
for arg in sys.argv[1:]:
    compare(arg)
