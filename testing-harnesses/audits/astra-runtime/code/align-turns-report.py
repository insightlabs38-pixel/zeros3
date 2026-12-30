"""Use all six permutations after initial triplet. Work fields
through refused are per request. RSS is sampled at turn end.
An orphan is a shortened plan with no pipeline observed in its slot."""
from pathlib import Path
from collections import defaultdict
from statistics import median
import sys

def report(path):
    lines=Path(path).read_text().splitlines()
    assert lines.count('PASS')==1 and lines[-1].startswith('probe=after')
    cells=defaultdict(list)
    for line in lines:
        v=dict(t.split('=',1) for t in line.split() if '=' in t)
        if line.startswith('diagnostic='):name=v['diagnostic']
        if line.startswith('turn='):r=v
        if line.startswith('pack raw='):assert line.count('compressed=')==1
        if line.startswith(('work ','cohort=','periods=','gcRuns=')):r.update(v)
        if line.startswith('guestCPUs='):
            print(name,'stealPct',round(100*int(v['stealTicks'])/int(v['ticks']),2))
        if line.startswith('case='):
            assert r['spec']==v['case']
            r.update(v)
            n=int(v['case'].split('/')[-1])
            assert r['cohort']==r['spec']
            keys='pipes excess starts alone plans orphan bytes expanded shares capacities groups logical charged refused'.split()
            for k in keys:r[k]=int(r[k])
            assert 0<=r['alone']<=r['starts'] and 0<=r['orphan']<=r['plans']
            assert 0<=r['refused']<=r['shares']
            if r['mode']=='0':assert not (r['starts'] or r['plans'] or r['shares'])
            if r['mode']=='2':assert r['alone']==r['orphan']==0
            for k in keys:r[k]/=n
            cells[r['spec']].append(r)
    assert len(cells)==(2 if name=='native' else 1)
    for spec,rows in sorted(cells.items()):
        assert [int(r['turn']) for r in rows]==list(range(21))
        assert ''.join(r['mode'] for r in rows)=='012012120201210102021'
        fields='MBs cpuUSop first95 p99 heapBop allocOp packBop preads expanded logical'.split()
        rest='pipes excess starts alone plans orphan bytes shares capacities groups charged refused rssKiB diskR diskW gcRuns throttledUS'.split()
        print(name,spec,'turn mode',*fields,*rest)
        for r in rows:print(name,spec,r['turn'],r['mode'],*(round(float(r[k]),3) for k in fields+rest))
        for mode in '012':
            print(name,spec,'med',mode,*(round(median(float(r[k]) for r in rows[3:] if r['mode']==mode),3) for k in fields+rest))
        for a,b in [(1,0),(2,0),(2,1)]:
            for k in fields:
                ratios=[]
                for j in range(3,21,3):
                    group=sorted(rows[j:j+3],key=lambda r:r['mode'])
                    if not float(group[b][k]):break
                    ratios.append(float(group[a][k])/float(group[b][k]))
                if len(ratios)==6:print(name,spec,f'{a}/{b}',k,'median',round(median(ratios),3),'all',*(round(x,3) for x in ratios))
for f in sys.argv[1:]:report(f)
