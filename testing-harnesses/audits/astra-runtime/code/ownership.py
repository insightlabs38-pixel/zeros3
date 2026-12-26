"""Peer copies and whole-run arena loans from the same signed client.
Capacity summed by additional user. Never equate with bytes allocated or saved."""
from pathlib import Path
import sys
print('set case arm Ps workers copies copiedLogicalB groups borrowedLogicalB sharedCapacityB packBop cpuUSop')
for p in sys.argv[1:]:
    arm=None
    for line in Path(p).read_text().splitlines():
        v=dict(t.split('=',1) for t in line.split() if '=' in t)
        if line.startswith('arm='):
            assert not arm and v['NOTRACE']=='0'
            arm=v
        if line.startswith('origin='):
            origin=v
        if line.startswith('cohort='):
            group=v
        if line.startswith('decode='):
            dec=v
        if line.startswith('case='):
            assert v['case']==group['cohort']==dec['decode']
            n=int(v['case'].split('/')[-1])
            vals=[int(x) for x in (dec['copies'],dec['avoidedB'],group['shares'],group['logical'],group['capacities'])]
            assert arm['arm']=='BE' or not any(vals[:2])
            assert arm['arm']=='BF' or not any(vals[2:])
            assert vals[4]>=vals[3]
            if arm['set'] in ('serial','inactive','held') or v['case'].split('/')[2]=='1':
                assert not any(vals)
            print(arm['set'],v['case'],arm['arm'],origin['procs'],origin['workers'],
                  *(f'{x/n:.3f}' for x in vals),v['packBop'],v['cpuUSop'])
            group=dec=None
        if line=='PASS':
            assert arm and not group and not dec
            arm=None
    assert not arm
