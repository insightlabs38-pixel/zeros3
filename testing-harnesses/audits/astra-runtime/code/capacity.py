"""Observed concurrent checkout capacity vs sampled process peak (high.py).
Only count reconstruction increases here. A refusal may be an oversized
loan that falls back to an exact private allocation."""
from pathlib import Path
import sys
print("set case arm outputPeakMiB maxTasks deferredBop windowGrants windowRefusals sharedEndB cpuUSop heapBop")
for f in sys.argv[1:]:
    arm=cap=None
    for line in Path(f).read_text().splitlines():
        v=dict(x.split('=',1) for x in line.split() if '=' in x)
        if line.startswith('arm='):
            assert not arm
            arm=v
        if line.startswith('capacity='):
            assert not cap and arm['arm']==v['mode']
            assert all(int(v[k])==0 for k in ['endB','endHeld','endTasks'])
            assert not int(v['deferredB']) or v['mode'] in ('stage','wave','roll')
            cap=v
        if line.startswith('case='):
            assert cap and cap['capacity']==v['case']
            n=int(v['case'].split('/')[-1])
            print(arm['set'],v['case'],cap['mode'],round(int(cap['peakB'])/2**20,3),
                  cap['peakTasks'],round(int(cap['deferredB'])/n),cap['windowGrants'],
                  cap['windowRefusals'],cap['endHeld'],v['cpuUSop'],v['heapBop'])
            cap=None
        if line=='PASS':
            assert arm and not cap
            arm=None
    assert not arm
