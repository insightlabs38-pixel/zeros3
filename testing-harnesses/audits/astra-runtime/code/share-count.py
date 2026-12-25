"""Signed packing and fanout receipts. Pack bytes are actual files at
compact time. Stored reads are payload+headers at the run layer only.
Copies count additional consumers supplied verified data. Discarded
speculation can be among the records decoded. No device IO inference."""
import sys
from pathlib import Path
print('set case arm traced packBytes logicalB raw compressed runRecordsOp copiesOp sharedLogicalBop runStoredBop previewB striped')
for file in sys.argv[1:]:
    arm=layout=mode=decoded=None
    for line in Path(file).read_text().splitlines():
        v=dict(t.split('=',1) for t in line.split() if '=' in t)
        if line.startswith('arm='):
            assert not arm
            arm=v
        if line.startswith('pack raw='):
            assert int(v['raw']) and int(v['compressed']) and int(v['ranked'])
            layout=v
        if line.startswith('control='):
            mode=v
        if line.startswith('decode='):
            decoded=v
        if line.startswith('case='):
            assert arm and layout and mode and decoded
            assert v['case']==decoded['decode']==mode['control']
            n=int(v['case'].split('/')[-1])
            measured=arm['NOTRACE']=='0'
            samples=[round(int(decoded[k])/n,3) for k in ['records','copies','avoidedB']]+[v['packBop']]
            print(arm['set'],v['case'],arm['arm'],int(measured),
                  *(layout[k] for k in ['physical','logical','raw','compressed']),
                  *(samples if measured else ['-']*4),mode['previewB'],mode['striped'])
            mode=decoded=None
        if line=='PASS':
            assert arm and layout and not mode and not decoded
            arm=layout=None
    assert not arm
