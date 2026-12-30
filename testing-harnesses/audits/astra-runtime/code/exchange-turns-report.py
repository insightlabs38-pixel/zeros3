"""First triplet warms process state. ReadAt and allocation bytes
are measurements. Cumulative checkout capacity and slack count the
same backing arrays repeatedly, not instantaneous memory footprint."""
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
        if line.startswith(('bank ','periods=','gcRuns=')):r.update(v)
        if line.startswith('guestCPUs='):
            print(name,'stealPct',round(100*int(v['stealTicks'])/int(v['ticks']),2))
        if line.startswith('case='):
            assert r['spec']==v['case']
            r.update(v)
            n=int(v['case'].split('/')[-1])
            keys='requests input arena small freshInput freshArena needFresh totalCap'.split()
            for k in keys:r[k]=int(r[k])
            r['allocated']=r['freshInput']+r['freshArena']
            r['slack']=r['totalCap']-r['input']-r['arena']
            assert 0<=r['needFresh']<=r['allocated']<=r['totalCap']
            assert r['slack']>=0 and 0<=r['small']<=r['requests']
            assert r['mode']!='2' or r['small']==0
            for k in keys+['allocated','slack']:r[k]/=n
            cells[int(r['step']),r['spec']].append(r)
    assert len(cells)==3
    for (step,spec),rows in sorted(cells.items()):
        assert [int(r['turn']) for r in rows]==list(range(21))
        assert ''.join(r['mode'] for r in rows)=='012012120201210102021'
        fields='MBs cpuUSop first95 p99 heapBop allocOp allocated slack packBop'.split()
        rest='requests input arena small freshInput freshArena needFresh totalCap preads diskR diskW gcRuns throttledUS'.split()
        print(name,step,spec,'turn mode',*fields,*rest)
        for r in rows:print(name,step,spec,r['turn'],r['mode'],*(round(float(r[k]),3) for k in fields+rest))
        for mode in '012':
            print(name,step,spec,'med',mode,*(round(median(float(r[k]) for r in rows[3:] if r['mode']==mode),3) for k in fields+rest))
        for a,b in [(1,0),(2,0),(2,1)]:
            for k in fields:
                ratios=[]
                for j in range(3,21,3):
                    group=sorted(rows[j:j+3],key=lambda r:r['mode'])
                    if not float(group[b][k]):break
                    ratios.append(float(group[a][k])/float(group[b][k]))
                if len(ratios)==6:print(name,step,spec,f'{a}/{b}',k,'median',round(median(ratios),3),'all',*(round(x,3) for x in ratios))
for f in sys.argv[1:]:report(f)
