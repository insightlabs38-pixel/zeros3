"""Concurrent high of live capacity at checkouts, not resident memory.
Private bytes released early include slack, may be reused many times.
Totals include any side clients. Count one shared input until final put."""
import sys
from pathlib import Path
print('set case policy inputMiB outputMiB combinedMiB tasks movedBop privateEarlyBop detachOp preads cpuUSop heapBop')
for file in sys.argv[1:]:
    arm=cap=None
    for line in Path(file).read_text().splitlines():
        v=dict(x.split('=',1) for x in line.split() if '=' in x)
        if line.startswith('arm='):
            assert arm is None
            arm=v
        if line.startswith('owned='):
            assert not cap and arm['arm']==v['policy'] and int(v['endBoth'])==0
            cap=v
        if line.startswith('case='):
            assert cap and cap['owned']==v['case']
            n=int(v['case'].split('/')[-1])
            assert not int(cap['detach']) or (cap['policy']=='return' and arm['set']!='serial')
            peaks=[round(int(cap[k])/2**20,2) for k in ('peakInput','peakOutput','peakBoth')]
            print(arm['set'],v['case'],cap['policy'],*peaks,cap['peakTasks'],
                  *(round(int(cap[k])/n,2) for k in ('movedB','earlyPrivateB','detach')),
                  v['preads'] if arm['NOTRACE']=='0' else '-',v['cpuUSop'],v['heapBop'])
            cap=None
        if line=='PASS':
            assert not cap and arm
            arm=None
    assert not arm
