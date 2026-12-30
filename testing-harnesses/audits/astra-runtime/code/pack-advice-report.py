"""For the same file layout, execution policy and advice arm, show
medians over all six counterbalanced pairs after initial warmup. An
observed page enters the union exactly once even if many readers ask.
Linux read_bytes is process-wide. Keep every unmatched call and warn
if the file-level and engine-level observations cannot be reconciled.
Unexplained excess can include metadata or other work in this process."""
from pathlib import Path
from collections import defaultdict
from statistics import median
import sys

for path in sys.argv[1:]:
    lines=Path(path).read_text().splitlines()
    assert lines.count('PASS')==1 and lines[-1].startswith('probe=after')
    cells=defaultdict(list)
    for line in lines:
        v=dict(t.split('=',1) for t in line.split() if '=' in t)
        if line.startswith('diagnostic='):group=v['diagnostic']
        if line.startswith('targets='):
            assert v['targets']=='1'
            length=int(v['length'])
            print(group,line)
        if line.startswith('turn='):r=v
        if line.startswith(('ledger ','cohort=','work ','samples=','control=','periods=')):r.update(v)
        if line.startswith('guestCPUs='):print(group,'stealPct',round(100*int(v['stealTicks'])/int(v['ticks']),2))
        if not line.startswith('case='):continue
        spec=v['case']
        assert r['spec']==spec==r['cohort']==r['control']
        n=int(spec.split('/')[-1])
        assert int(spec.split('/')[2])==n
        r.update(v)
        assert int(r['policy'])==(0 if group=='native' else 2)
        assert (group=='prefix')==(int(r['previewB'])>0)
        reads=round(float(r['preads'])*n)
        observed=int(r['calls'])
        asked=int(r['requested'])
        delta=asked-int(r['packBop'])*n
        r['exact']=int(int(r['other'])==0 and observed==reads>0 and 0<=delta<n)
        if not r['exact']:print('unmatched',group,spec,r['turn'],r['burst'],reads,observed,delta,r['other'])
        if observed:assert 0<=int(r['lo'])<int(r['hi'])<=length
        for k,src in [('storage','diskR'),('union','unionB'),('asked','requested'),('expanded','expanded'),('lo','lo'),('hi','hi')]:
            r[k]=int(r[src])/2**20
        r['excessMiB']=r['storage']-r['union']
        r['cpuMS']=float(v['cpuUSop'])*n/1000
        r['cores']=r['cpuMS']/float(v['wallMS'])
        cells[spec,r['burst']].append(r)
    assert len(cells)==dict(native=6,held=4,prefix=4)[group]
    for (spec,phase),seq in cells.items():
        assert [int(r['turn']) for r in seq]==list(range(14))
        assert ''.join(r['advice'] for r in seq)=='01011010010110'
        blocks=[{r['advice']:r for r in seq[i:i+2]} for i in range(2,14,2)]
        fields='storage union excessMiB asked calls lo hi expanded cpuMS wallMS first95 p99 cores fgMax diskW'.split()
        print(group,spec,phase,'advice tracked nonzero',*fields)
        for k in '01':
            print(group,spec,phase,k,sum(b[k]['exact'] for b in blocks),sum(b[k]['storage']>0 for b in blocks),
                  *(round(median(float(b[k][f]) for b in blocks),4) for f in fields))
        for f in ('storage','union','asked','cpuMS','wallMS','first95'):
            if not all(float(b['0'][f]) for b in blocks):continue
            ratios=[float(b['1'][f])/float(b['0'][f]) for b in blocks]
            print(group,spec,phase,'random/normal',f,round(median(ratios),4),sum(x<1 for x in ratios),*(round(x,4) for x in ratios))
