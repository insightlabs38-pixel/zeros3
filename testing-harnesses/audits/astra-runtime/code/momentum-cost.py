"""Per byte checked by the HTTP client. Count only the prefix on
abandoned GETs, including all handler work through closure. Keep
pack file ReadAt and OS disk accounting separate. Loan sizes include
unused bytes. Reuse alone cannot establish a reduction in work."""
from collections import defaultdict
from pathlib import Path
import sys

def report(path):
    lines=Path(path).read_text().splitlines()
    assert lines.count('PASS')==8 and lines[-1].startswith('probe=after')
    cases=defaultdict(lambda:defaultdict(list))
    fixtures=set()
    workers={}
    for line in lines:
        v=dict(t.split('=',1) for t in line.split() if '=' in t)
        if line.startswith('arm='):
            name,arm=v['set'],v['arm']
            assert v['NOTRACE']=='0'
            rows=[]
        if line.startswith('origin='):
            source=v['origin']
            size=int(v['bytes'])
            workers[arm]=v['workers']
            procs=v['procs']
        if line.startswith('pack raw='):
            fixtures.add((source,size,procs,line))
        if line.startswith('cohort='):
            row=v
        if line.startswith(('periods=','control=','gcRuns=','decode=')):
            row.update(v)
        if line.startswith('case='):
            row.update(v)
            spec=row['case']
            assert spec==row['cohort']==row['decode']==row['control']
            key,width,clients,n=spec.split('/')
            n=int(n)
            preview=int(row['previewB'])
            assert (name=='early')==(preview>0)
            useful=preview or int(width)*1024 or (size if key=='exe' else 8<<20)
            assert abs(n*useful/float(row['wallMS'])/1000-float(row['MBs']))<0.3
            rows.append((row,n,useful))
        if line.startswith('guestCPUs='):
            steal=100*int(v['stealTicks'])/int(v['ticks'])
            for row,n,useful in rows:
                scale=n*useful
                vals=[useful,float(row['packBop'])/useful,float(row['preads']),
                      int(row['diskR'])/scale,int(row['diskW'])/scale,
                      int(row['logical'])/scale,int(row['charged'])/scale,
                      int(row['heapBop'])/useful,float(row['cpuUSop'])*1000/useful,
                      float(row['cpuUSop'])*n/1000/float(row['wallMS']),
                      int(row['p99']),int(row['gcRuns']),int(row['gcPauseUS']),
                      int(row['throttledUS']),steal]
                cases[row['case']][arm].append(vals)
    assert len(fixtures)==1 and set(workers)=={'CF','S','BX2','CZ'}
    for spec,arms in cases.items():
        assert set(arms)==set(workers) and all(len(rs)==2 for rs in arms.values())
        for i in range(2):
            for arm in ('CF','S','BX2','CZ'):
                vals=arms[arm][i]
                print(name,spec,i+1,arm,*(round(x,4) for x in vals))
    if name=='early':
        assert len(cases)==2
        aborted,requested=sorted(cases,key=lambda k:int(k.split('/')[1]))
        for arm in workers:
            for i,(x,y) in enumerate(zip(cases[aborted][arm],cases[requested][arm]),1):
                assert x[0]==y[0]
                print('abort/range',arm,i,'pack calls alloc cpu p99',
                      *(round(x[k]/y[k],4) if y[k] else '-' for k in (1,2,7,8,10)))
print('group spec pair arm usefulB packPerB callsOp diskRPerB diskWPerB loanPerB chargedPerB heapPerB cpuNSperB cores p99 gcRuns gcPauseUS throttledUS stealPct')
for arg in sys.argv[1:]:
    report(arg)
