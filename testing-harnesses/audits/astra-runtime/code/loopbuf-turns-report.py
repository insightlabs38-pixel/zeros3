"""0 CF, 1 EP, 2 EU. maxLive is bytes per cell. Preserve all ratios after three warm turns.
Discarded counts verified packed task bytes that never reached next.
Partial first and last records count as used when read, regardless of
network delivery. Serial demand has its own byte counter."""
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
        if line.startswith(('work ','cohort=','periods=','gcRuns=','matched=')):r.update(v)
        if line.startswith('paced='):
            assert v['completed']==v['scheduled']==r['spec'].split('/')[-1]
            r['tiny99' if v['paced']=='tiny' else 'side99']=v['p99']
        if line.startswith('guestCPUs='):
            print(name,'stealPct',round(100*int(v['stealTicks'])/int(v['ticks']),2))
        if line.startswith('case='):
            assert r['spec']==r['cohort']==v['case']
            r.update(v)
            n=int(v['case'].split('/')[-1])
            work='pipeline inline demandB submitted taskBytes launched overlap materialized consumed expanded raw withheld pressure leads progressB pauses stalledNS rings ringTasks joint wrapped ringB legacyB ringHeld denied maxLive live logical charged'.split()
            for k in work:r[k]=int(r[k])
            r['discarded']=r['materialized']-r['consumed']
            assert 0<=r['discarded']<=r['materialized']<=r['expanded']+r['raw']
            assert r['launched']<=r['submitted'] and r['overlap']<=r['submitted']
            assert r['live']==0 and r['joint']<=r['ringTasks'] and r['ringB']<=r['taskBytes']
            assert r['ringHeld']==r['rings']*(8*1024*1024+256*1024)
            if r['mode']!='2':assert not (r['ringHeld'] or r['ringTasks'] or r['denied'] or r['wrapped'])
            if r['mode']=='0':assert all(r[k]==0 for k in 'leads progressB pauses stalledNS'.split())
            assert r['progressB']<=r['taskBytes'] and r['leads']<=r['overlap']
            if r['mode']=='0':
                assert all(r[k]==0 for k in 'inline demandB overlap withheld pressure'.split())
            if r['inline']:assert r['pipeline']>0
            for k in work+['discarded']:
                if k!='maxLive':r[k]/=n
            cells[r['spec']].append(r)
    assert len(cells)==dict(lone=1,cut=2,later=2,busy=3,other=2)[name]
    for spec,rows in cells.items():
        assert [int(r['turn']) for r in rows]==list(range(21))
        assert ''.join(r['mode'] for r in rows)=='012012120201210102021'
        fields='MBs cpuUSop first95 p99 heapBop allocOp packBop preads expanded raw logical taskBytes'.split()
        rest='pipeline inline demandB submitted launched overlap withheld pressure leads progressB pauses stalledNS rings ringTasks joint wrapped ringB legacyB ringHeld denied maxLive live materialized consumed discarded charged diskR diskW gcRuns throttledUS'.split()
        labels=rest
        print(name,spec,'turn mode',*fields,*labels)
        for r in rows:print(name,spec,r['turn'],r['mode'],*(round(float(r[k]),4) for k in fields+rest))
        for mode in '012':
            print(name,spec,'med',mode,*(round(median(float(r[k]) for r in rows[3:] if r['mode']==mode),4) for k in fields+rest))
        for a,b in [(1,0),(2,0),(2,1)]:
            for k in fields+['maxLive','legacyB']:
                ratios=[]
                for j in range(3,21,3):
                    group=sorted(rows[j:j+3],key=lambda r:r['mode'])
                    if not float(group[b][k]):break
                    ratios.append(float(group[a][k])/float(group[b][k]))
                if len(ratios)==6:print(name,spec,f'{a}/{b}',k,'median',round(median(ratios),3),'all',*(round(x,3) for x in ratios))
for f in sys.argv[1:]:report(f)
