"""Charged bytes summed at group creation, not a simultaneous high.
Additional-reader capacities count a shared allocation once per borrower.
Do not combine either with sampled process RSS or per-request allocation."""
from pathlib import Path
import sys
print('group case arm groups loans chargedB loanedCapacityB loanedLogicalB refused packB cpuUSop')
for file in sys.argv[1:]:
    arm=row=None
    for line in Path(file).read_text().splitlines():
        v=dict(t.split('=',1) for t in line.split() if '=' in t)
        if line.startswith('arm='):
            assert not arm and v['NOTRACE']=='0'
            arm=v
        if line.startswith('cohort='):
            assert not row
            row=v
        if line.startswith('case='):
            assert arm and row and v['case']==row['cohort']
            n=int(v['case'].split('/')[-1])
            a=[int(row[k]) for k in ('groups','shares','charged','capacities','logical','refused')]
            assert min(a)>=0 and a[3]>=a[4] and bool(a[2])==bool(a[0])
            assert arm['arm'] in ('BX','CA') or not any(a)
            print(arm['set'],v['case'],arm['arm'],*(f'{x/n:.3f}' for x in a),v['packBop'],v['cpuUSop'])
            row=None
        if line=='PASS':
            assert arm and not row
            arm=None
    assert not arm
