"""Report all paired orders and the measured byte ledger. Decoder inputs
count logical bytes, including side work. Do not sum them with displaced
bytes, which are logical chunk boundaries preceding actual CDC fallbacks.
Staged is cumulative charge presented for publication, not RSS or residency."""
from pathlib import Path
from statistics import median
from itertools import permutations
import sys
payback=sys.argv[1:2]==['--payback']
counts='direct directNS hit hitNS unseeded slower avoid demote recover peer stale'.split() if payback else []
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
        if line.startswith(('cost ','cohort=','periods=','matched=')):
            r.update(v)
        if line.startswith('paced='):
            assert v['completed']==v['scheduled']==r['spec'].split('/')[-1]
            r[v['paced']+'_p99']=v['p99']
        if line.startswith('case='):
            assert v['case']==r['spec']==r['cohort'] and r['matched']=='burst'
            n=int(v['case'].split('/')[-1])
            r.update(v)
            assert float(r['wallMS'])*1000+10>=max(int(r[f+'Finish']) for f in ('fg','history','tiny'))
            for k in 'decoded compressed private cloned prefix tail staged displaced active resumed saved logical'.split():
                r[k]=int(r[k])/n
            assert abs(r['prefix']-r['private']-r['cloned'])<.01
            assert r['displaced']<=r['prefix'] and r['compressed']<=r['decoded']
            if r['mode']=='0':
                assert r['prefix']==r['tail']==r['staged']==r['active']==0
            assert r['resumed']<=r['cloned']
            if r['mode']=='0' or not payback and r['mode']=='1':
                assert r['resumed']==r['saved']==0
            if payback:
                for k in counts:r[k]=int(r[k])
                if r['mode']!='2':assert all(r[k]==0 for k in counts)
                assert 2*r['demote']<=r['slower']<=r['hit']
                assert r['unseeded']<=r['hit'] and r['recover']<=r['demote']
                assert r['avoid']<=r['direct']+r['stale']
                for k in ('direct','hit'):
                    r[k+'US']=r[k+'NS']/1000/max(1,r[k])
            r['hash']=r['private']+r['tail']
            r['fraction']=int(r['throttled'])/max(int(r['periods']),1)
            rows.append(r)
        if line=='PASS':
            ok=True
        if line.startswith('guestCPUs='):
            print(name,'stealPct',round(100*int(v['stealTicks'])/int(v['ticks']),2))
        if line.startswith('probe=after'):
            after=True
    assert ok and after and len(rows)==24
    fields='fgFinish cpuUSop first95 p99 long-hist4_p99 tiny_p99 wallMS heapBop packBop decoded compressed'.split()
    extra='prefix private cloned tail hash staged displaced active resumed saved logical preads diskR diskW fraction'.split()+counts+(['directUS','hitUS'] if payback else [])
    print('set block turn mode case',*fields,*extra)
    blocks=[]
    seen=set()
    for j in range(6):
        block=rows[4*j:4*j+4]
        assert [int(r['turn']) for r in block]==list(range(4)) and all(int(r['order'])==j for r in block)
        assert block[0]['mode']=='0' and block[0]['spec']=='exe/0/1/3'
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
for f in sys.argv[1+payback:]:
    parse(Path(f))
