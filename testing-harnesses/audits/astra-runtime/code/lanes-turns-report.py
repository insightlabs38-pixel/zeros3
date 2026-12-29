"""Compare all matched orders with a warmed cache. Scheduler histogram
deltas count runtime samples whose lower bucket bounds exceed the shown
delay, including clients. Counts cannot identify individual requests.
Queue time is summed concurrent wall time per response."""
from pathlib import Path
from statistics import median
from itertools import permutations
import sys
def parse(path):
    rows=[]
    ok=False
    after=False
    for line in Path(path).read_text().splitlines():
        v=dict(w.split('=',1) for w in line.split() if '=' in w)
        if line.startswith('diagnostic='):
            name=v['diagnostic']
        if line.startswith('order='):
            r=v
        if line.startswith(('hot ','cohort=','periods=','matched=')):
            r.update(v)
        if line.startswith('paced='):
            assert v['completed']==v['scheduled']==r['spec'].split('/')[-1]
            r[v['paced']+'_p99']=v['p99']
        if line.startswith('case='):
            assert v['case']==r['spec']==r['cohort'] and r['matched']==('burst' if name in ('burst','quota') else 'steady')
            n=int(v['case'].split('/')[-1])
            r.update(v)
            assert float(r['wallMS'])*1000+10>=max(int(r[f+'Finish']) for f in ('fg','history','tiny'))
            for k in 'joined bytes resumed pages admitted queued waitNS peak samplesAll ge1ms ge10ms'.split():
                r[k]=int(r[k])
            assert 0<=r['joined']<=r['bytes']
            assert r['samplesAll']>=r['ge1ms']>=r['ge10ms']>=0
            assert 0<=r['queued']<=r['admitted']<=r['pages'] and r['joined']+r['resumed']<=r['bytes']
            if r['mode']=='0':assert r['admitted']==r['waitNS']==0
            r['queuedUS']=r['waitNS']/1000/n
            for k in ('joined','bytes','resumed','pages','admitted','queued'):r[k]/=n
            r['fraction']=int(r['throttled'])/max(int(r['periods']),1)
            rows.append(r)
        if line=='PASS':
            ok=True
        if line.startswith('guestCPUs='):
            print(name,'stealPct',round(100*int(v['stealTicks'])/int(v['ticks']),2))
        if line.startswith('probe=after'):
            after=True
    assert ok and after and len(rows)==24
    fields='fgFinish cpuUSop first95 p99 long-hist4_p99 tiny_p99 wallMS heapBop packBop fgDue95'.split()
    extra='joined bytes resumed pages admitted queued queuedUS peak samplesAll ge1ms ge10ms preads diskR diskW fraction'.split()
    print('set block turn mode case',*fields,*extra)
    blocks=[]
    seen=set()
    for j in range(6):
        block=rows[4*j:4*j+4]
        assert [int(r['turn']) for r in block]==list(range(4)) and all(int(r['order'])==j for r in block)
        assert block[0]['mode']=='0' and block[0]['spec']=='exe/0/1/4'
        assert len(set(r['spec'] for r in block[1:]))==1
        seen.add(tuple(r['mode'] for r in block[1:]))
        blocks.append({r['mode']:r for r in block[1:]})
        for r in block:
            print(name,j,r['turn'],r['mode'],r['spec'],*[round(float(r[k]),3) for k in fields+extra])
    assert seen==set(permutations('012'))
    for a,b in ('10','20','21'):
        for k in fields:
            if any(float(m[b][k])==0 for m in blocks):continue
            ratios=[float(m[a][k])/float(m[b][k]) for m in blocks]
            print(name,a+'/'+b,k,'median',round(median(ratios),3),'all',*[round(x,3) for x in ratios])
for f in sys.argv[1:]:
    parse(Path(f))
