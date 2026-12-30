"""Weighted counts rather than ratios of medians. Separate initial
pipeline participation from demand cost. After the first triplet every
spec has six independent orderings in the same process."""
from pathlib import Path
from collections import Counter,defaultdict
import sys
print('group spec mode turns requests pipes overflow starts alone plans orphan orphanPct demand joinedMiB expandedMiB packMB reads')
for f in sys.argv[1:]:
    acc=defaultdict(Counter)
    lines=Path(f).read_text().splitlines()
    assert lines.count('PASS')==1 and lines[-1].startswith('probe=after')
    for line in lines:
        v=dict(t.split('=',1) for t in line.split() if '=' in t)
        if line.startswith('diagnostic='):name=v['diagnostic']
        if line.startswith('turn='):r=v
        if line.startswith(('work ','cohort=')):r.update(v)
        if line.startswith('case=') and int(r['turn'])>=3:
            assert r['spec']==v['case']==r['cohort']
            n=int(r['spec'].split('/')[-1])
            assert int(r['pipes'])+int(r['excess'])==n
            a=acc[r['spec'],r['mode']]
            a.update({k:int(r[k]) for k in 'pipes excess starts alone plans orphan shares logical expanded'.split()})
            a.update(turns=1,requests=n,pack=n*float(v['packBop']),reads=n*float(v['preads']))
    for (spec,m),a in sorted(acc.items()):
        assert a['turns']==6
        print(name,spec,m,*(a[k] for k in 'turns requests pipes excess starts alone plans orphan'.split()),
              round(100*a['orphan']/a['plans'],2) if a['plans'] else '-',a['shares'],
              *(round(a[k]/2**20,2) for k in ('logical','expanded')),round(a['pack']/1e6,2),round(a['reads']))
