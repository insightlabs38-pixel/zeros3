from pathlib import Path
import sys
print('set case arm width grantsOp queuedOp waitUSop arrivalsOp deferredOp clippedOp noLeadOp')
for name in sys.argv[1:]:
    arm=row=None
    for line in Path(name).read_text().splitlines():
        v=dict(k.split('=',1) for k in line.split() if '=' in k)
        if line.startswith('arm='):
            assert arm is None
            arm=v
        elif line.startswith('turn='):
            assert row is None and v['mode']==arm['arm']
            row=v
        elif line.startswith('case='):
            assert row['turn']==v['case']
            n=int(v['case'].split('/')[-1])
            k=['grants','queued','durationNS','arrivals','deferred','clipped','noLead']
            values=[int(row[key]) for key in k]
            assert row['mode']!='AP' or not any(values)
            assert row['mode']=='BU' or not values[4]
            assert values[4]<=values[3]
            values[2]/=1e3
            print(arm['set'],v['case'],arm['arm'],row['width'],*(round(x/n,4) for x in values))
            row=None
        elif line=='PASS':
            assert arm and row is None
            arm=None
    assert row is None and arm is None
