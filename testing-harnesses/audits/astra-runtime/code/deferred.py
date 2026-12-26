"""Per completed signed request. Pack bytes count native run reads. The
deferred logical total cannot measure decoder CPU or a resident footprint."""
from pathlib import Path
import sys
print('set case arm workers deferredRuns deferredLogicalB maxSharedMiB packBop readsOp cpuUSop allocBop p99us')
for file in sys.argv[1:]:
    arm=decision=sample=None
    for line in Path(file).read_text().splitlines():
        v=dict(x.split('=',1) for x in line.split() if '=' in x)
        if line.startswith('arm='):
            assert arm is None and v['NOTRACE']=='0'
            arm=v
        if line.startswith('origin='):
            w=int(v['workers'])
        if line.startswith('staged='):
            assert not decision
            decision=v
        if line.startswith('samples='):
            sample=int(v['heldMaxB'])/2**20
        if line.startswith('case='):
            spec=v['case']
            assert spec==decision['staged']
            n=int(spec.split('/')[-1])
            r,b=(int(decision[k]) for k in ('deferredRuns','deferredLogical'))
            assert (r==0)==(b==0)
            if arm['arm']=='AP' or w<2:
                assert not r
            if sample is not None:assert 0<=sample<=64
            print(arm['set'],spec,arm['arm'],w,f'{r/n:.3f}',f'{b/n:.0f}',sample if sample is not None else '-',
                  *(v[k] for k in 'packBop preads cpuUSop heapBop p99'.split()))
            decision=sample=None
        if line=='PASS':
            assert arm and not decision
            arm=None
    assert not arm
