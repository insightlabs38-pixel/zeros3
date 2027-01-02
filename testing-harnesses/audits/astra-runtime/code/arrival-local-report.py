"""Local per-request counts. Compare within the same process and block,
then compare replication across processes with and without pack trace.
Private includes raw records, so avoid estimating inflation from it."""
from pathlib import Path
from statistics import median
import sys
keys='runs lent owner joins absent carry prior early available private first reused capacity input'.split()
fields='cpuUSop p99 first95 heapBop packBop diskR'.split()+keys
order='0132 1203 2310 3021 2310 3021 0132 1203'.split()
print('group mode',*fields)
print('group comparison cpu lower p99 first95 alloc sharedDelta capacityDelta inputDelta cpuBlocks')
shapes=set()
for path in sys.argv[1:]:
    lines=Path(path).read_text().splitlines()
    assert lines.count('PASS')==1 and lines[-1].startswith('probe=after')
    rows=[]
    for line in lines:
        v=dict(w.split('=',1) for w in line.split() if '=' in w)
        if line.startswith('diagnostic='):
            name=v['diagnostic']
            off=int(v['off'])
            assert off==int(name not in ('traced','repeat'))
        if line.startswith('origin='):
            total=int(v['bytes'])
            assert v['workers']=='1'
            if name!='held':shapes.add(line)
        if line.startswith('pack raw=') and name!='held':shapes.add(line)
        if line.startswith('block='):
            j,t=divmod(len(rows),4)
            assert (int(v['block']),int(v['turn']),v['mode'])==(j,t,order[j][t])
            mode=int(v['mode'])
            spec=v['spec']
            n=int(spec.split('/')[-1])
        if line.startswith('reader '):
            r={k:int(v[k]) for k in keys}
            assert int(v['closed'])==n
            assert r['private']+r['first']+r['reused']==total*n
            assert r['owner']+r['joins']+r['absent']==r['runs']
            if mode!=2:assert r['carry']==r['input']==r['prior']==0
            if mode in (0,3):assert not r['early']
        if line.startswith('cohort='):
            assert v['cohort']==spec
            for k,m in [('logical','reused'),('charged','capacity'),('groups','joins')]:
                assert int(v[k])==(0 if off else r[m]),(name,k,v[k],r[m])
        if line.startswith('case='):
            assert v['case']==spec and (float(v['packBop'])==0)==bool(off)
            rows.append({**{k:w/n for k,w in r.items()},**{k:float(v[k]) for k in fields if k not in keys}})
    assert len(rows)==32
    blocks=[dict(zip(o,rows[4*j:4*j+4])) for j,o in enumerate(order)]
    for m in '0123':
        print(name,m,*(round(median(b[m][k] for b in blocks),3) for k in fields))
    for t,c in [('3','0'),('1','03'),('2','03'),('2','1')]:
        def avg(b,m,k):return sum(b[i][k] for i in m)/len(m)
        def ratios(k):return [avg(b,t,k)/avg(b,c,k) for b in blocks]
        def delta(k):return median(avg(b,t,k)-avg(b,c,k) for b in blocks)
        cpu=ratios('cpuUSop')
        print(name,t+'/'+c,round(median(cpu),3),sum(x<1 for x in cpu),
              *(round(median(ratios(k)),3) for k in ['p99','first95','heapBop']),
              *(round(delta(k),2) for k in ['reused','capacity','input']),
              ','.join(f'{x:.3f}' for x in cpu))
assert len(shapes) in (0,2)
