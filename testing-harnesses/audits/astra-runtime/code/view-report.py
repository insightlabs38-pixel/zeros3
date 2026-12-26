"""Span cursor probes (excluding body-level lookups), short-read calls,
long response bytes and process-wide syscalls with both endpoints."""
from pathlib import Path
import sys
print("set arm case checksOp shortHits partsPerHit borrowedBop copiedBop syscwOp cpuUSop p99US")
for file in sys.argv[1:]:
    arm=w=None
    for line in Path(file).read_text().splitlines():
        v=dict(x.split('=',1) for x in line.split() if '=' in x)
        if line.startswith('arm='):
            assert not arm
            arm=v
        if line.startswith('views='):
            assert not w and (v['direct']=='true')==(arm['arm']=='view')
            w=v
        if line.startswith('case='):
            assert w and w['views']==v['case']
            n=int(v['case'].split('/')[-1])
            hits=int(w['shortHits'])
            print(arm['set'],arm['arm'],v['case'],round(int(w['checks'])/n,2),hits,
                  round(int(w['shortParts'])/hits,2) if hits else '-',
                  *(round(int(w[k])/n) for k in ('longBorrow','longCopy')),
                  round(int(v['syscw'])/n,2),v['cpuUSop'],v['p99'])
            w=None
        if line=='PASS':
            assert arm and not w
            arm=None
    assert not arm
