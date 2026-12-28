"""Demand counts cover planned run lengths, including unread records.
Reused bytes reflect shared verified pieces actually returned by CF.
Peak RSS is measured separately. Compare the first prefix and raw
controls in the same process with the matching compressed work."""
from pathlib import Path
import sys
print("group arm case demandRuns demandMB peers sharedMB chargedMB missedRuns packMB preads cpuUSop activeCPUs first95 p99")
for path in sys.argv[1:]:
    arm=c=None
    for line in Path(path).read_text().splitlines():
        v=dict(x.split('=',1) for x in line.split() if '=' in x)
        if line.startswith('arm='):
            assert arm is None and v['NOTRACE']=='0'
            arm=v['arm']
            group=v['set']
        elif line.startswith('cohort='):
            assert arm and c is None
            c=v
        elif line.startswith('case='):
            assert c and c['cohort']==v['case']
            n=int(v['case'].split('/')[-1])
            runs,demand,peers,reused,paid,refused=(int(c[k])/n for k in 'shares capacities groups logical charged refused'.split())
            assert (runs==0)==(demand==0)
            if arm=='CF' or v['case'].startswith(('bulk/','exe/309/')) or v['case'].split('/')[2]=='1':
                assert not runs
            cores=float(v['cpuUSop'])*n/1000/float(v['wallMS'])
            print(group,arm,v['case'],*(f'{x:.4f}' for x in (runs,demand/1e6,peers,reused/1e6,paid/1e6,refused,float(v['packBop'])/1e6)),v['preads'],v['cpuUSop'],f'{cores:.3f}',v['first95'],v['p99'])
            c=None
        elif line=='PASS':
            assert arm and c is None
            arm=None
    assert not arm
