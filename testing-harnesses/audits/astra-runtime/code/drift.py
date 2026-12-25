"""Pool only repetitions of a byte-identical binary from the same cell.
Keep full ranges and process counts. Compare scheduled with service
latencies separately. CPU/throttle counters include colocated clients."""
from collections import defaultdict
from statistics import median
from pathlib import Path
import sys
rows=defaultdict(list)
for path in sys.argv[1:]:
    arm=None
    for line in Path(path).read_text().splitlines():
        x=dict(f.split("=",1) for f in line.split() if '=' in f)
        if line.startswith('arm='):
            assert arm is None
            label=x['arm']
            arm={'CX':'CN','AX':'AP','MX':'AM','SX':'AS','TX':'AT'}.get(label,label)
            group=x['set']
            fields={}
        if line.startswith('periods='):
            fields['throttlePct']=100*float(x['throttled'])/max(float(x['periods']),1)
        if line.startswith('gcRuns='):
            fields['pauseMS']=float(x['gcPauseUS'])/1000
        if line.startswith('side='):
            fields[x['side']+'Service99ms']=float(x['p99'])/1000
        if line.startswith('paced='):
            fields[x['paced']+'Due99ms']=float(x['p99'])/1000
            fields[x['paced']+'Pending']=int(x['outstanding'])
        if line.startswith('case='):
            assert arm
            fields.update({f:float(x[f]) for f in ('MBs','cpuUSop','heapBop','packBop')})
            fields['p99ms']=float(x['p99'])/1000
            rows[group,x['case'],arm].append(fields)
            fields={}
        if line=='PASS':
            assert arm and not fields
            arm=None
    assert arm is None
print('set case arm n field min median max')
for k,lines in sorted(rows.items()):
    for field in lines[0]:
        v=[line[field] for line in lines]
        print(*k,len(v),field,*(f'{n:.2f}' for n in (min(v),median(v),max(v))))
