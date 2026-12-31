"""Mechanism medians per request with 8 paired order blocks. Times for
hash, crc and lock wait are cumulative across readers, in microseconds.
Per-request medians are block summaries, never pooled percentiles."""
from pathlib import Path
from statistics import median
import sys
orders=['0132','1203','2310','3021','2310','3021','0132','1203']
def read(p):
    rows={}
    seen=[]
    specs={}
    passed=after=False
    r=None
    for line in Path(p).read_text().splitlines():
        v=dict(x.split('=',1) for x in line.split() if '=' in x)
        if line.startswith('diagnostic='):group=v['diagnostic']
        if line.startswith('order='):
            assert r is None
            b,t,m,h=map(int,(v[x] for x in ('order','turn','mode','step')))
            assert orders[b][t]==str(m)
            assert specs.setdefault(h,v['spec'])==v['spec']
            seen.append((b,t,h))
            r=v
        if line.startswith(('cost ','periods=','cohort=','chunkHits=')):
            r.update(v)
        if line.startswith('cache={'):
            w=dict(x.split(':',1) for x in line[7:-1].split())
            r['window']=w['Bytes']
            assert int(w['Bytes'])<=int(w['Budget'])
        if line.startswith('case='):
            assert v['case']==r['spec']==r['cohort']
            r.update(v)
            n=int(r['spec'].split('/')[-1])
            for k in 'decoded material hits checks checked sha copied cloned fallbacks chunkHits misses diskR diskW'.split():
                r[k]=int(r[k])/n
            for k in ['crcNS','hashNS','waitNS']:
                r[k[:-2]+'US']=int(r[k])/1000/n
            assert int(r['keptB'])<=int(r['budgetB'])
            assert r['material']<=r['checked']
            if m in (0,3) or group=='only':
                assert r['material']==r['sha']==r['cloned']==r['copied']==0
            if m==1:assert r['sha']==0
            if m==2:assert r['cloned']==0 and r['sha']>=r['material']
            if group=='clockless':assert int(r['budgetB'])==0
            r['throttle']=int(r['throttled'])/max(1,int(r['periods']))
            rows[h,b,m]=r
            r=None
        if line=='PASS':passed=True
        if line.startswith('probe=after'):
            assert passed
            after=True
    steps={'only':1,'held':3,'clockless':3,'nine':2}[group]
    assert r is None and passed and after and len(specs)==steps
    assert seen==[(b,t,h) for b in range(8) for t in range(4) for h in range(steps)]
    return group,specs,rows
def show(p):
    name,specs,rows=read(p)
    for h,spec in specs.items():
        print(name,h,spec)
        keys='cpuUSop wallMS p99 first95 heapBop packBop decoded material hits checks checked waitUS crcUS hashUS sha copied cloned fallbacks chunkHits misses keptB window throttle diskR diskW'.split()
        print('mode',*keys)
        def vector(m,k):return [float(rows[h,b,m][k]) for b in range(8)]
        for m in range(4):
            print(m,*(round(median(vector(m,k)),3) for k in keys))
        print('pair metric median lower first last min max by-block')
        for a,b in [(3,0),(1,0),(2,0),(2,1)]:
            for k in 'cpuUSop wallMS p99'.split():
                x=[i/j for i,j in zip(vector(a,k),vector(b,k))]
                first=[i for i,w in zip(x,orders) if w.index(str(a))<w.index(str(b))]
                last=[i for i,w in zip(x,orders) if w.index(str(a))>w.index(str(b))]
                assert len(first)==len(last)==4
                print(str(a)+'/'+str(b),k,round(median(x),3),sum(v<1 for v in x),
                      *(round(v,3) for v in [median(first),median(last),min(x),max(x),*x]))
for p in sys.argv[1:]:show(p)
