"""Balanced post-warmup medians and paired ratios. No interpretation of
process lifetime high-water as a per-turn peak. Count successful compressed
and raw validation bytes separate from issued logical queue bytes."""
from pathlib import Path
from collections import defaultdict
from statistics import median
import sys

crossing='--crossing' in sys.argv
if crossing:sys.argv[sys.argv.index('--crossing')]='--partner'
partner='--partner' in sys.argv
if partner:sys.argv.remove('--partner')
early_route='--routefirst' in sys.argv
assert not partner or not early_route
if early_route:sys.argv.remove('--routefirst')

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
            work='opened claimed launched submitted taskBytes immediate drained declines expanded raw logical charged'.split()
            if early_route:work+=['routed','denied']
            if partner:work='routed pipeline submitted taskBytes started taken discarded produced used expanded raw waitNS logical charged'.split()
            if crossing:work+=['pages','forward','reserved']
            for k in work:r[k]=int(r[k])
            if crossing:
                assert r['reserved']==r['pages']*262144
                assert r['started']+r['forward']<=r['pages']*64
                if r['mode']!='2':assert r['pages']==0
            if early_route:
                if r['mode']=='2':
                    assert 0<=r['denied']<=r['routed']<=r['denied']+r['opened']
                else:assert r['routed']==r['denied']==0
            if partner:
                assert r['started']==r['taken']+r['discarded']
                assert 0<=r['used']<=r['produced']<=r['expanded']
                if r['started']:assert r['routed']>0
                if r['mode']!='2':assert not any(r[k] for k in 'routed started produced taken discarded waitNS'.split())
                if r['mode']=='1':assert r['pipeline']==r['submitted']==r['taskBytes']==0
                r['waitUS']=r['waitNS']/1000/n
            else:
                assert r['claimed']<=r['opened'] and r['launched']<=r['submitted']
                # p.next reenters serial on every requested record. The two
                # counters measure calls with and without earlier workers.
                if r['drained']:assert r['launched']>0
                if r['immediate']:assert r['opened']>0
                if r['mode']=='2' or early_route:
                    assert r['launched']<=2*r['claimed']
                    if r['immediate']:assert r['claimed']<r['opened']
                if r['mode']=='1':assert not any(r[k] for k in work[:8])
                if not early_route and r['mode']!='2':assert r['claimed']==r['declines']==0
            if name=='mixed':assert r['matched']=='burst'
            for k in work:r[k]/=n
            cells[r['spec']].append(r)
    assert len(cells)==dict(native=4,held=2,mixed=1,early=2,lone=1,cut=2,other=1)[name]
    for spec,rows in cells.items():
        assert [int(r['turn']) for r in rows]==list(range(21))
        assert ''.join(r['mode'] for r in rows)=='012012120201210102021'
        fields='MBs cpuUSop first95 p99 heapBop allocOp packBop preads expanded raw logical taskBytes'.split()
        if name=='mixed':fields+=['side99','tiny99','fgFinish']
        rest='opened claimed launched submitted immediate drained declines charged diskR diskW gcRuns throttledUS'.split()
        if early_route:rest+=['routed','denied']
        if partner:rest='routed pipeline submitted started taken discarded produced used waitUS charged diskR diskW gcRuns throttledUS'.split()
        if crossing:rest+=["pages","forward","reserved"]
        labels=[k+'Calls' if k in ('drained','immediate') else k for k in rest]
        print(name,spec,'turn mode',*fields,*labels)
        for r in rows:print(name,spec,r['turn'],r['mode'],*(round(float(r[k]),4) for k in fields+rest))
        for mode in '012':
            print(name,spec,'med',mode,*(round(median(float(r[k]) for r in rows[3:] if r['mode']==mode),4) for k in fields+rest))
        for a,b in [(1,0),(2,0),(2,1)]:
            for k in fields:
                ratios=[]
                for j in range(3,21,3):
                    group=sorted(rows[j:j+3],key=lambda r:r['mode'])
                    if not float(group[b][k]):break
                    ratios.append(float(group[a][k])/float(group[b][k]))
                if len(ratios)==6:print(name,spec,f'{a}/{b}',k,'median',round(median(ratios),3),'all',*(round(x,3) for x in ratios))
for f in sys.argv[1:]:report(f)
