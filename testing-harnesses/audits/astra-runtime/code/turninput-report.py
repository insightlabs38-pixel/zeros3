"""Only DN maps task counters. Capacity is cumulative, not live bytes.
Reuses are transfers retaining the same private input backing array.
Count an early release even when a worker had no immediate successor.
Compare actual process memory separately with tracing off."""
from pathlib import Path
from collections import Counter
import sys

for path in sys.argv[1:]:
    lines=Path(path).read_text().splitlines()
    assert lines.count('PASS')==6 and lines[-1].startswith('probe=after')
    counts=Counter()
    shape=set()
    for line in lines:
        v=dict(t.split('=',1) for t in line.split() if '=' in t)
        if line.startswith('arm='):
            arm=v['arm']
            group=v['set']
            rss=group=='sampled'
            assert int(v['NOTRACE'])==int(rss)
            counts[arm]+=1
            rows=[]
        if line.startswith('origin='):origin=line
        if line.startswith('pack raw='):shape.add((origin,line))
        if line.startswith('cohort='):r=v
        if line.startswith(('samples=','periods=','gcRuns=')):r.update(v)
        if line.startswith('case='):
            r.update(v)
            assert r['cohort']==r['case']
            r['n']=int(r['case'].split('/')[-1])
            rows.append(r)
        if line.startswith('process '):proc=v
        if line.startswith('guestCPUs='):
            assert rows
            steal=100*int(v['stealTicks'])/int(v['ticks'])
            if rss:
                assert len(rows)==4 and int(rows[1]['fgMax'])>1
                print(group,arm,counts[arm],'startMiB peakMiB processMiB allocatedMiB cores stealPct',
                      round(int(rows[0]['startKiB'])/1024,2),
                      round(max(int(r['highKiB']) for r in rows)/1024,2),
                      round(int(proc['maxrss'])/1024,2),
                      round(sum(int(r['heapBop'])*r['n'] for r in rows)/2**20,2),
                      round(sum(float(r['cpuUSop'])*r['n'] for r in rows)/1000/sum(float(r['wallMS']) for r in rows),3),
                      round(steal,2))
            elif arm=='DN':
                for i,r in enumerate(rows):
                    tasks,released,reused,capacity=map(int,(r[k] for k in ('groups','shares','refused','capacities')))
                    assert 0<=reused<=tasks and 0<=released<=tasks
                    if r['case'].startswith('bulk/'):assert not released and not capacity
                    print(group,arm,counts[arm],i,r['case'],'tasks early reused capacityBop packBop heapBop cpuUSop p99 stealPct',
                          tasks,released,reused,round(capacity/r['n']),r['packBop'],r['heapBop'],r['cpuUSop'],r['p99'],round(steal,2))
    assert len(shape)==1 and counts=={'CF':2,'DM':2,'DN':2}
