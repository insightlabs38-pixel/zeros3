"""Compare distribution medians without pooling independent processes."""
import statistics as st,sys
from collections import defaultdict
groups=defaultdict(list)
for f in sys.argv[1:]:
    row=None
    for line in open(f):
        vals=dict(w.split('=',1) for w in line.split() if '=' in w)
        if line.startswith('arm='):
            assert row is None
            key=tuple(vals[k] for k in ('work','clients','procs','arm'))
            row={}
        if line.startswith('periods='):
            row['throttlePct']=100*int(vals['throttled'])/int(vals['periods'])
            row['parentCPU']=int(vals['cpuUS'])/1e6
            row['peakMiB']=int(vals['maxRSSKiB'])/1024
        if line.startswith('slots='):
            row['missed']=int(vals['missed'])
        if line.startswith('phase='):
            row[vals['phase']+'99']=int(vals['p99'])/1000
        if line.startswith('clients='):
            row['MBs']=float(vals['MBs'])
        if line.strip()=='PASS':
            assert all(k in row for k in ['missed','scheduled99','roundtrip99','handler99','startLag99','MBs'])
            groups[key].append(row)
            row=None
    assert row is None
print('work clients Ps arm n field min median max')
for key,group in sorted(groups.items()):
    for field in sorted(group[0]):
        v=[r[field] for r in group]
        print(*key,len(v),field,*(f'{x:.2f}' for x in (min(v),st.median(v),max(v))))
