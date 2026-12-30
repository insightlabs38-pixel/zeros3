"""Each ordering starts with empty data caches. Counters for
cache activity and CPU include side clients. Show per-GET work even
when an arm has zero activity, plus the six adjacent timing ratios."""
from collections import defaultdict
from pathlib import Path
from statistics import median
import re
import sys

def emit(path,late=False):
    lines=Path(path).read_text().splitlines()
    assert lines.count('PASS')==1 and sum(l.startswith('probe=after') for l in lines)==1
    groups=defaultdict(list)
    last=defaultdict(int)
    first=None
    for line in lines:
        v=dict(p.split('=',1) for p in line.split() if '=' in p)
        if line.startswith('diagnostic='):
            name=v['diagnostic']
        elif line.startswith('turn='):
            r=v
            if first is None: first=r['spec']
            if r['spec']==first: last.clear()
        elif line.startswith(('work ','periods=')):
            r.update(v)
        elif line.startswith('cache={'):
            c={k:int(n) for k,n in re.findall(r'(\w+):(\d+)',line)}
            assert c['Corrupt']==0 and c['Bytes']<=c['Budget']
            r['used']=c['Bytes']
            for k in ('SpanKept','SpanHits','Evictions'):
                r[k]=c[k]-last[k]
                assert r[k]>=0
                last[k]=c[k]
        elif line.startswith('paced='):
            r[v['paced']+'99']=v['p99']
            r[v['paced']+'Done']=int(v['completed'])/max(1,int(v['scheduled']))
        elif line.startswith('guestCPUs='):
            print(name,'stealPct',round(int(v['stealTicks'])*100/int(v['ticks']),3))
        elif line.startswith('case='):
            assert r['spec']==v['case']
            r.update(v)
            n=int(r['case'].split('/')[-1])
            raw='covers probes edges copied eligible possible replaced wire materialized SpanKept SpanHits Evictions'.split()
            if late:raw+='waiting crossed late early suffix offered'.split()
            for k in raw:
                r[k]=int(r[k])
            if late:
                assert 0<=r['late']<=r['crossed']<=r['waiting']
                assert 0<=r['suffix']<=r['offered']
                assert r['replaced']==r['possible']
                if r['mode']!='2':assert r['late']==r['suffix']==0
            assert 0<=r['replaced']<=r['possible']<=r['eligible']
            # possible is the full intersection. copied counts only
            # fallback blocks and can include failed partial attempts.
            # Prior served parts can supply the rest of an intersection.
            assert not r['possible'] or 0<r['copied'] and r['probes']>0
            if r['mode']=='2':assert r['replaced']==r['possible']
            assert r['mode']!='0' or r['probes']==r['possible']==r['copied']==0
            assert late or r['mode']=='2' or r['replaced']==0
            for k in raw:
                r[k]/=n
            r['throttle']=int(r['throttled'])/max(1,int(r['periods']))
            groups[v['case']].append(r)
    assert len(groups)==3
    for spec,rows in groups.items():
        assert [int(r['turn']) for r in rows]==list(range(21))
        assert ''.join(r['mode'] for r in rows)=='012012120201210102021'
        fields='MBs cpuUSop first95 p99 heapBop allocOp materialized wire SpanKept SpanHits Evictions'.split()
        if 'tiny99' in rows[0]:
            fields+=['tiny99','medium99','tinyDone','mediumDone']
        extra='covers probes edges copied eligible possible replaced used packBop throttle throttledUS diskR diskW'.split()
        if late:extra+='waiting crossed late early suffix offered'.split()
        print(name,spec,'turn mode',*fields,*extra)
        for r in rows:
            print(name,spec,r['turn'],r['mode'],*[round(float(r[k]),3) for k in fields+extra])
        for a,b in [(1,0),(2,0),(2,1)]:
            for k in fields:
                ratios=[]
                for i in range(3,21,3):
                    block=sorted(rows[i:i+3],key=lambda r:r['mode'])
                    den=float(block[b][k])
                    if not den:break
                    ratios.append(float(block[a][k])/den)
                if len(ratios)==6:
                    print(name,spec,f'{a}/{b}',k,'median',round(median(ratios),3),'ratios',*[round(x,3) for x in ratios])
for path in sys.argv[1:]:
    emit(path,Path(path).name.startswith('dti-'))
