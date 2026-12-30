"""Sum client phases within a process. Sampled service RSS excludes setup
and uses a five millisecond ticker, so may miss short peaks. Process HWM
includes setup, fixture creation and teardown. Only the flush intervention
observes anonymous RSS and scavenged heap at each quiescent boundary."""
from collections import defaultdict
from pathlib import Path
import sys

def report(f):
    lines=Path(f).read_text().splitlines()
    assert lines.count('PASS')==4 and lines[-1].startswith('probe=after')
    order=[]
    identities=set()
    results=defaultdict(list)
    keys='setupEndMiB highMiB growthMiB processHighMiB beforeAnonMaxMiB afterAnonMaxMiB afterHeapMaxMiB allocatedMiB samples fgMax GC pauseMS cores cpuS wallS throttledS diskR diskW minor major stealPct'.split()
    print('group arm pair',*keys)
    for line in lines:
        v=dict(t.split('=',1) for t in line.split() if '=' in t)
        if line.startswith('arm='):
            name,arm=v['set'],v['arm']
            assert name in ('warm','flush') and v['NOTRACE']=='1'
            order.append(arm)
            rows=[]
            r={}
        if line.startswith('origin='):origin=line
        if line.startswith('pack raw='):identities.add((origin,line))
        if line.startswith(('samples=','gcRuns=','periods=')):r.update(v)
        if line.startswith('phase=') and v['phase']!='setup':
            r[v['stage']]=v
        if line.startswith('case='):
            r.update(v)
            for stage in ('beforeGC','scavenged'):
                assert (stage in r)==(name=='flush')
                if stage in r:assert r[stage]['phase']==r['case']
            r['n']=int(r['case'].split('/')[-1])
            rows.append(r)
            r={}
        if line.startswith('process '):proc=v
        if line.startswith('guestCPUs='):
            assert [r['case'] for r in rows]==['exe/5153/4/77','exe/0/10/67','exe/5153/4/77','exe/5153/4/77']
            def total(k):return sum(float(r[k]) for r in rows)
            def weighted(k):return sum(float(r[k])*r['n'] for r in rows)
            start=int(rows[0]['startKiB'])/1024
            high=max(int(r['highKiB']) for r in rows)/1024
            cpu=weighted('cpuUSop')/1e6
            wall=total('wallMS')/1000
            extra=['-']*3
            if name=='flush':
                extra=[max(int(r[stage][key]) for r in rows)/size for stage,key,size in
                       [('beforeGC','anonKiB',1024),('scavenged','anonKiB',1024),('scavenged','heapAllocB',2**20)]]
            vals=[start,high,high-start,int(proc['maxrss'])/1024,*extra,weighted('heapBop')/2**20,
                  total('samples'),max(int(r['fgMax']) for r in rows),total('gcRuns'),total('gcPauseUS')/1000,
                  cpu/wall,cpu,wall,total('throttledUS')/1e6,total('diskR'),total('diskW'),
                  int(proc['minflt']),int(proc['majflt']),100*int(v['stealTicks'])/int(v['ticks'])]
            assert len(vals)==len(keys)
            results[arm].append(dict(zip(keys,vals)))
            print(name,arm,len(results[arm]),*(round(x,3) if x!='-' else x for x in vals))
    trial,=set(results)-{'CF'}
    assert len(identities)==1 and trial in ('CZ','DM','DK')
    arms=['CF',trial,trial,'CF']
    assert order==(arms if name=='warm' else [trial,'CF','CF',trial])
    for i,(a,b) in enumerate(zip(results['CF'],results[trial]),1):
        print(name,trial+'/CF',i,*(k+'='+str(round(b[k]/a[k],4)) for k in ['highMiB','processHighMiB','allocatedMiB','cpuS','wallS','minor']))
for f in sys.argv[1:]:report(f)
