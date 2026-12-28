"""Count only full immutable page continuations actually cloned.
Elapsed time includes signed clients. Do not subtract client costs."""
import sys
from pathlib import Path
print("group case clonedBop cpuUSop first95 p99 MBs packBop preads")
for p in sys.argv[1:]:
    joined=arm=None
    for line in Path(p).read_text().splitlines():
        v=dict(t.split('=',1) for t in line.split() if '=' in t)
        if line.startswith('arm='):
            assert not arm and v['NOTRACE']=='0'
            arm=v
        elif line.startswith('clonedB='):
            assert joined is None and arm['arm']=='CP'
            joined=int(v['clonedB'])
        elif line.startswith('case=') and arm['arm']=='CP':
            n=int(v['case'].split('/')[-1].split('+')[0])
            assert joined is not None and joined>=0 and joined%131072==0
            if v['case'].split('/')[1]!='0':assert joined==0
            print(arm['set'],v['case'],round(joined/n),*[v[k] for k in 'cpuUSop first95 p99 MBs packBop preads'.split()])
            joined=None
        elif line=='PASS':
            assert arm and joined is None
            arm=None
    assert arm is None
