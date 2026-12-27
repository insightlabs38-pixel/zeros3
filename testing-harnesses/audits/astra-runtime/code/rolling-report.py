"""A coalesced run can serve arbitrarily many checked groups without
retaining more than two private output destinations. Early only counts verified logical bytes in packRunReader.record after
validation, excluding cache or single CAS. Other rows leave this off.
Controls should
show no rolling tasks even while other speculative work remains live."""
from pathlib import Path
import sys
print('set case arm runsOp groupsOp nonrawBop peakPairs checkedBop inflatedBop')
for f in sys.argv[1:]:
    arm=r=None
    for line in Path(f).read_text().splitlines():
        v=dict(x.split('=',1) for x in line.split() if '=' in x)
        if line.startswith('arm='):
            assert arm is None
            arm=v
        elif line.startswith('rolling='):
            assert r is None and not int(v['live'])
            assert arm['arm']=='roll' or all(int(v[k])==0 for k in ('started','groups','logicalB','high'))
            r=v
        elif line.startswith('case='):
            assert r and r['rolling']==v['case']
            n=int(v['case'].split('/')[-1])
            print(arm['set'],v['case'],arm['arm'],*(round(int(r[k])/n,3) for k in ('started','groups','logicalB')),r['high'],*(round(int(r[k])/n,2) if arm['set']=='early' else '-' for k in ('verified','inflated')))
            r=None
        elif line.strip()=='PASS':
            assert arm and r is None
            arm=None
    assert arm is None
