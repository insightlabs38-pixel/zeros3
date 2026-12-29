"""Signed per-GET costs. Requested scratch bytes, frame lengths and
backing array allocations have distinct counters. None represent RSS."""
from collections import defaultdict
from pathlib import Path
from statistics import median
import re
import sys

def report(path):
    lines=Path(path).read_text().splitlines()
    assert lines.count('PASS')==1 and sum(l.startswith('probe=after') for l in lines)==1
    groups=defaultdict(list)
    for line in lines:
        v=dict(p.split('=',1) for p in line.split() if '=' in p)
        if line.startswith('diagnostic='):
            name=v['diagnostic']
        elif line.startswith('origin='):
            length=int(v['bytes'])
        elif line.startswith('turn='):
            r=v
        elif line.startswith('work '):
            events=list(v)
            r.update(v)
        elif line.startswith('periods='):
            r['throttle']=int(v['throttled'])/max(1,int(v['periods']))
            r['throttledUS']=int(v['throttledUS'])
        elif line.startswith('cache={'):
            c={k:int(n) for k,n in re.findall(r'(\w+):(\d+)',line)}
            assert c['Corrupt']==0 and c['Bytes']<=c['Budget']
        elif line.startswith('guestCPUs='):
            print(name,'stealPct',round(int(v['stealTicks'])*100/int(v['ticks']),3))
        elif line.startswith('case='):
            assert r['spec']==v['case']
            r.update(v)
            _,kib,_,n=r['case'].split('/')
            n=int(n)
            for k in events:
                r[k]=int(r[k])/n
            assert r['mode'] in '12' or r['forward']==0
            assert r['mode'] in '23' or r['earlier']==0
            assert r['oversize']<=r['output']
            r['bytes']=r['moved']+r['forward']
            # A whole cache hit need not run the long reader.
            assert r['bytes']<= (int(kib)*1024 or length)+.01
            groups[r['case']].append(r)
    assert len(groups)==2
    for spec,rows in groups.items():
        assert [int(r['turn']) for r in rows]==list(range(36))
        assert ''.join(r['mode'] for r in rows)=='012301321203231030213021231012030132'
        fields='MBs cpuUSop first95 p99 heapBop allocOp'.split()+events
        extra='packBop throttle throttledUS diskR diskW'.split()
        print(name,spec,'turn mode',*fields,*extra)
        for r in rows:
            print(name,spec,r['turn'],r['mode'],*[round(float(r[k]),3) for k in fields+extra])
        for m in '0123':
            block=[r for r in rows[4:] if r['mode']==m]
            print(name,spec,'med',m,*[round(median(float(r[k]) for r in block),3) for k in fields+extra])
        for a,b in [(1,0),(2,1),(2,0),(3,0)]:
            for k in ('cpuUSop','first95','p99','heapBop','output','lower'):
                ratios=[]
                for i in range(4,36,4):
                    block=sorted(rows[i:i+4],key=lambda r:r['mode'])
                    den=float(block[b][k])
                    if not den:break
                    ratios.append(float(block[a][k])/den)
                if len(ratios)==8:
                    print(name,spec,f'{a}/{b}',k,'median',round(median(ratios),3),'ratios',*[round(x,3) for x in ratios])
for path in sys.argv[1:]:
    report(path)
