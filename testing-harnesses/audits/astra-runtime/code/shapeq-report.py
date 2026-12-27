"""Per request. Bytes counted at different layers overlap. Lower counts
actual misses, already counts matching served spans, literal misses
include programs supplied by a program cache. Pin demand is a sum of
logical piece sizes, even on hits. Never interpret it as disk traffic."""
import sys
from pathlib import Path
header=None
for name in sys.argv[1:]:
    arm=p=None
    for line in Path(name).read_text().splitlines():
        v=dict(x.split('=',1) for x in line.split() if '=' in x)
        if line.startswith('arm='):
            assert not arm
            arm=v
        if line.startswith('shape='):
            assert arm and not p
            spec=v.pop('shape')
            p={k:int(n) for k,n in v.items()}
            assert p['fallback']==sum(p[k] for k in ('residual','overlap','reordered','unsupported'))
            assert p['literalFull']+p['literalSlice']<=p['literalMiss']
            assert p['literalWire']<=p['largeWire']<=p['wire']
            if "spliced" in p:
                assert p["scratch"]<=p["added"]<=p["xorCopy"]
                assert p["spliced"]<=p["fallback"]
                assert p["copied"]+p["added"]+p["available"]-p["scratch"]<=p["rejectedCopyB"]
            if not header:
                header=list(p)
                print('set case',*header)
            assert list(p)==header
        if line.startswith('case='):
            assert arm and p and spec==v['case']
            n=int(spec.split('/')[-1])
            print(arm['set'],spec,*(round(j/n,2) for j in p.values()))
            p=None
        if line.strip()=='PASS':
            assert arm and not p
            arm=None
    assert not arm
