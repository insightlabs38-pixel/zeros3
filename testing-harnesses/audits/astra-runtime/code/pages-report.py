"""Signed BV and BY or BR, CD, CE and CF traffic. Count repeated bytes delivered from the exact
verified record rather than inferring work from object overlap. Capacity
is cumulative allocation class charged on first page use, not an RSS peak.
A matching peer can join with zero effective reuse."""
from pathlib import Path
import sys

print("group case arm peers sharedB chargedB refused packB preads cpuUSop diskR")
for path in sys.argv[1:]:
    arm=row=None
    for line in Path(path).read_text().splitlines():
        v=dict(t.split('=',1) for t in line.split() if '=' in t)
        if line.startswith('arm='):
            assert arm is None and v['NOTRACE']=='0' and v['arm'] in ('BV','BY','BR','CD','CE','CF')
            arm=v
        if line.startswith('cohort='):
            assert row is None and v['shares']==v['capacities']=='0'
            row=v
        if line.startswith('case='):
            assert arm and row and v['case']==row['cohort']
            n=int(v['case'].removesuffix('+scrub').split('/')[-1])
            peers,shared,cost,refused=a=[int(row[k]) for k in ('groups','logical','charged','refused')]
            assert min(a)>=0 and (not shared or cost) and (peers or not any(a))
            if arm['arm'] in ('BV','BR') or v['case'].split('/')[2]=='1':
                assert not any(a), (arm,row)
            print(arm['set'],v['case'],arm['arm'],*(f'{x/n:.3f}' for x in a),
                  v['packBop'],v['preads'],v['cpuUSop'],v['diskR'])
            row=None
        if line=='PASS':
            assert arm and not row
            arm=None
    assert arm is None
