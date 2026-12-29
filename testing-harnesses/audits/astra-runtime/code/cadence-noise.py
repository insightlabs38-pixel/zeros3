"""Examine the inactive raw comparison. Correlations describe turns with
the same number of signed reads, and cannot separate cause and effect.
Cgroup throttle duration is cumulative across runnable work."""
from pathlib import Path
from statistics import median,correlation
import sys
def ranks(a):
    return [sum(y<x for y in a)+0.5*sum(y==x for y in a) for x in a]
for f in sys.argv[1:]:
    lines=Path(f).read_text().splitlines()
    assert lines[-1].startswith('probe=after') and lines.count('PASS')==1
    rows=[]
    for line in lines:
        v=dict(x.split('=',1) for x in line.split() if '=' in x)
        if line.startswith('origin='):assert v['workers']=='2'
        if line.startswith('turn='):r=v
        if line.startswith(('work ','periods=','cohort=','gcRuns=')):r.update(v)
        if line.startswith('case=bulk/'):
            assert v['case']==r['spec']=='bulk/0/4/53'
            assert all(r[k]=='0' for k in 'shares capacities refused expanded logical toPipe toSerial between'.split())
            r.update(v)
            if int(r['turn'])>=3 and r['mode']!='2':
                r['throttle']=int(r['throttled'])/max(1,int(r['periods']))
                r['cores']=53*float(r['cpuUSop'])/1000/float(r['wallMS'])
                rows.append(r)
        if line.startswith('guestCPUs='):
            print(Path(f).name,'stealPct',round(int(v['stealTicks'])*100/int(v['ticks']),2))
    assert len(rows)==12
    print('turn mode pipes peers cpuUSop p99 packBop preads cores throttle throttledUS gcRuns')
    for r in rows:
        print(r['turn'],r['mode'],r['pipes'],r['peers'],*(round(float(r[k]),4) for k in 'cpuUSop p99 packBop preads cores throttle throttledUS gcRuns'.split()))
    for k in 'cpuUSop p99 packBop throttledUS'.split():
        pairs=[{r['mode']:float(r[k]) for r in rows[i:i+2]} for i in range(0,12,2)]
        ratios=[p['1']/p['0'] for p in pairs if p['0']]
        if len(ratios)==6:print(k,'1/0',round(median(ratios),3),'ratios',*[round(v,3) for v in ratios])
    for x in ['pipes','packBop','throttledUS','preads']:
        def rank(k):return ranks([float(r[k]) for r in rows])
        if len(set(rank(x)))>1:
            print(x,'rank corr. with CPU and p99',*[round(correlation(rank(x),rank(k)),3) for k in ('cpuUSop','p99')])
