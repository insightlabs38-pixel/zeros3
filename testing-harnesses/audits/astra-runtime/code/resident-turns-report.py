"""Same store, six orderings after three warmups. Delta cache events
include side clients when present. Suppression saves staging bytes only."""
from collections import defaultdict
from pathlib import Path
from statistics import median
import re
import sys

def emit(path):
    lines=Path(path).read_text().splitlines()
    assert lines.count('PASS')==1 and sum(l.startswith('probe=after') for l in lines)==1
    groups=defaultdict(list)
    last=defaultdict(int)
    for line in lines:
        v=dict(p.split('=',1) for p in line.split() if '=' in p)
        if line.startswith('diagnostic='):
            name=v['diagnostic']
        elif line.startswith('turn='):
            r=v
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
            raw='eligible staged refunded grouped regular collections requested complete SpanKept SpanHits Evictions'.split()
            for k in raw:
                r[k]=int(r[k])
            assert r['eligible']==r['staged']+r['refunded']<=r['requested']
            assert r['refunded']==r['regular']+r['grouped']
            assert r['mode']!='0' or not r['refunded']
            for k in raw:
                r[k]/=n
            r['throttle']=int(r['throttled'])/max(1,int(r['periods']))
            groups[v['case']].append(r)
    assert len(groups)==2
    for spec,rows in groups.items():
        assert [int(r['turn']) for r in rows]==list(range(21))
        assert ''.join(r['mode'] for r in rows)=='012012120201210102021'
        fields='MBs cpuUSop first95 p99 heapBop allocOp staged eligible SpanKept SpanHits Evictions'.split()
        if 'tiny99' in rows[0]:
            fields+=['tiny99','medium99','tinyDone','mediumDone']
        extra='collections requested refunded regular grouped complete used packBop throttle throttledUS diskR diskW'.split()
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
    emit(path)
