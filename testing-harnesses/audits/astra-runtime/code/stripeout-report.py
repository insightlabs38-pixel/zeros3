"""Extra payload sent per stream write by provenance. Per-op totals
include side traffic. syscw counts process writes across both endpoints."""
from pathlib import Path
import sys
print('set case arm MBs cpuUSop serialJoinedOp serialBop pipeJoinedOp pipeBop syscwOp runBop preads p99US')
for file in sys.argv[1:]:
    arm=m=None
    for line in Path(file).read_text().splitlines():
        v=dict(x.split('=',1) for x in line.split() if '=' in x)
        if line.startswith('arm='):
            assert not arm
            arm=v
        if line.startswith('packed='):
            assert arm['arm']==v['mode'] and m is None
            m=v
        if line.startswith('case='):
            assert m and v['case']==m['packed']
            n=int(v['case'].split('/')[-1])
            assert not int(m['serialB']) or m['mode'] in ('serial','both')
            assert not int(m['readyB']) or (m['mode'] in ('ready','both') and arm['set']!='serial')
            print(arm['set'],m['packed'],m['mode'],v['MBs'],v['cpuUSop'],
                  *(round(int(m[k])/n,2) for k in ('serialN','serialB','readyN','readyB')),
                  round(int(v['syscw'])/n,2),
                  *(v[k] if arm['NOTRACE']=='0' else '-' for k in ('packBop','preads')),v['p99'])
            m=None
        if line=='PASS':
            assert arm and not m
            arm=None
    assert not arm
