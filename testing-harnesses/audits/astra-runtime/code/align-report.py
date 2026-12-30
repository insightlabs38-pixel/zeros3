"""Demand probe counts are starts, not successful joins. Serial reuse sums
record bytes across all readers. Physical costs below include the full
server-side work even when the client closes immediately after its preview."""
from pathlib import Path
from collections import defaultdict
import sys

print('group case arm pair workers pipeKiB runsOp plannedBOp exitsOp joinsOp sharedBOp reservedBOp packPerB readCalls diskRperB diskWperB heapPerB cpuNSperB cores first95 p99 gcRuns throttledUS stealPct')
for f in sys.argv[1:]:
    lines=Path(f).read_text().splitlines()
    assert lines.count('PASS')==8 and lines[-1].startswith('probe=after')
    counts=defaultdict(int)
    fixtures=set()
    arms={'CF','DL','DL4','S'}
    for line in lines:
        v=dict(t.split('=',1) for t in line.split() if '=' in t)
        if line.startswith('arm='):
            a=v['arm']
            group=v['set']
            ki=int(v['pipeKiB'])
            assert v['NOTRACE']=='0' and a in arms and ki==(4096 if a=='DL4' else 1024)
            result=[]
        if line.startswith('origin='):
            w=int(v['workers'])
            size=int(v['bytes'])
            identity=(v['origin'],size,v['procs'])
            assert (w==1)==(a=='S')
        if line.startswith('pack raw='):fixtures.add((identity,line))
        if line.startswith('cohort='):c=v
        if line.startswith(('control=','periods=','gcRuns=','decode=')):c.update(v)
        if line.startswith('case='):
            spec=v['case']
            assert c['cohort']==c['control']==c['decode']==spec
            key,width,readers,n=spec.split('/')
            preview=int(c['previewB'])
            assert (group=='early')==(preview>0)
            useful=preview or int(width)*1024 or (size if key=='exe' else 8<<20)
            n=int(n)
            scale=n*useful
            assert abs(scale/float(v['wallMS'])/1000-float(v['MBs']))<0.3
            counts[spec,a]+=1
            runs,planned,joins,shared,booked=[int(c[k])/n for k in 'shares capacities groups logical charged'.split()]
            exits=int(c['refused'])/n if a in ('DL','DL4') else '-'
            if exits!='-':assert exits<=runs
            if a in ('CF','S') or key!='exe' or width!='0':assert not planned and not runs
            cpu=float(v['cpuUSop'])
            vals=[runs,planned,exits,joins,shared,booked,float(v['packBop'])/useful,
                  float(v['preads']),int(v['diskR'])/scale,int(v['diskW'])/scale,
                  int(v['heapBop'])/useful,cpu*1000/useful,cpu*n/1000/float(v['wallMS']),
                  int(v['first95']),int(v['p99']),int(c['gcRuns']),int(c['throttledUS'])]
            result.append([group,spec,a,counts[spec,a],w,ki,*vals])
        if line.startswith('guestCPUs='):
            assert result
            for row in result:
                print(*(round(x,5) if type(x)==float else x for x in row),round(100*int(v['stealTicks'])/int(v['ticks']),3))
    assert len(fixtures)==1 and counts and set(counts.values())=={2}
    for spec,a in counts:
        assert {k for s,k in counts if s==spec}==arms
