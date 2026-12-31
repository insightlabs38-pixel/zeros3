"""Three matched arms within six independently ordered blocks per load.
Keep zero-wait and active rows. Conditional summaries describe the
mechanism only. Admission responds to demand and is not randomized.
The 99th percentile is the largest observation with these counts.
"""
from pathlib import Path
from statistics import median
import sys

def parse(path):
    blocks=[{} for _ in range(6)]
    for l in path.read_text().splitlines():
        v=dict(p.split('=',1) for p in l.split() if '=' in p)
        if l.startswith('diagnostic='):group=v['diagnostic']
        if l.startswith('order='):r=v
        if l.startswith(('matched=','gcRuns=','periods=','hot ')):r.update(v)
        if l.startswith('paced='):
            assert v['completed']==v['scheduled'] and int(v['completed'])<100 and v['p99']==v['max']
            for k in ('p50','p95','p99'):r[v['paced']+k]=v[k]
        if l.startswith('case=') and int(r['turn']):
            r.update(v)
            n=int(r['spec'].split('/')[-1])
            assert n<100 and r['spec']==r['case']
            block=blocks[int(r['order'])]
            assert r['mode'] not in block
            r['waitUS']=int(r['waitNS'])/1000/n
            r['admittedPct']=100*int(r['admitted'])/int(r['pages'])
            r['throttlePct']=100*int(r['throttled'])/max(1,int(r['periods']))
            block[r['mode']]=r
    assert all(set(b)==set('012') for b in blocks)
    def show(*fields):print(group,*(round(k,4) if isinstance(k,float) else k for k in fields))
    for m in '012':
        arm=[b[m] for b in blocks]
        for k in 'admittedPct waitUS queued peak ge1ms ge10ms throttlePct gcPauseUS'.split():
            x=[float(r[k]) for r in arm]
            show(m,k,'median',median(x),'all',*x)
    for k in 'fgFinish cpuUSop first95 p50 p95 p99 fgDue95 long-hist4p50 long-hist4p95 long-hist4p99 tinyp50 tinyp95 tinyp99'.split():
        a=[float(b['2'][k])/float(b['0'][k]) for b in blocks]
        drop=[median(a[:i]+a[i+1:]) for i in range(6)]
        inactive=[x for x,b in zip(a,blocks) if not int(b['2']['admitted'])]
        early=[x for x,b in zip(a,blocks) if int(b['2']['turn'])<int(b['0']['turn'])]
        late=[x for x,b in zip(a,blocks) if int(b['2']['turn'])>int(b['0']['turn'])]
        assert len(early)==len(late)==3
        show('2/0',k,median(a),'lower',sum(x<1 for x in a),'omit1',min(drop),max(drop),
             'early',median(early),'late',median(late),'inactive',len(inactive),median(inactive) if inactive else '-')

for f in sys.argv[1:]:parse(Path(f))
