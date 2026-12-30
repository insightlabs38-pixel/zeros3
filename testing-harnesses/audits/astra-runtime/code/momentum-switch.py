"""Compare the same stream at distinct positions. Service peaks are
samples. Allocation columns exclude the post-phase GC intervention."""
from pathlib import Path
from collections import defaultdict
import sys
print('group arm trial step spec allocMBop allocOp sumAllocMB peakMiB startMiB liveMiB GC CPUus p99 throttledUS stealPct')
for path in sys.argv[1:]:
    lines=Path(path).read_text().splitlines()
    assert lines.count('PASS')==4 and lines[-1].startswith('probe=after')
    index=defaultdict(list)
    fixtures=set()
    for line in lines:
        v=dict(t.split('=',1) for t in line.split() if '=' in t)
        if line.startswith('arm='):
            name,arm=v['set'],v['arm']
            assert v['NOTRACE']=='1'
            rows=[]
            r={}
        if line.startswith('origin='):
            assert int(v['bytes'])>5153*1024 and int(v['workers'])>1
            fixtures.add((v['origin'],v['bytes'],v['workers'],v['procs']))
        if line.startswith(('samples=','periods=','gcRuns=')):r.update(v)
        if line.startswith('phase=') and v['stage']=='scavenged' and v['phase']!='setup':
            r['live']=int(v['heapAllocB'])/2**20
        if line.startswith('case='):
            assert int(v['packBop'])==0 and int(r['samples'])>0
            assert ('live' in r)==(name=='flush')
            r.update(v)
            rows.append(r)
            r={}
        if line.startswith('guestCPUs='):
            assert [r['case'] for r in rows]==['exe/5153/4/77','exe/0/10/67','exe/5153/4/77','exe/5153/4/77']
            index[arm].append(rows)
            for i,r in enumerate(rows):
                n=int(r['case'].split('/')[-1])
                print(name,arm,len(index[arm]),i,r['case'],round(int(r['heapBop'])/1e6,4),r['allocOp'],
                      round(n*int(r['heapBop'])/1e6,3),round(int(r['highKiB'])/1024,2),
                      round(int(r['startKiB'])/1024,2),round(r['live'],2) if 'live' in r else '-',
                      r['gcRuns'],r['cpuUSop'],r['p99'],r['throttledUS'],round(100*int(v['stealTicks'])/int(v['ticks']),2))
    assert len(fixtures)==1
    trial,=set(index)-{"CF"}
    assert trial in ("CZ","DK","DM") and len(index["CF"])==len(index[trial])==2
    for i,(x,y) in enumerate(zip(index['CF'],index[trial]),1):
        def total(a):
            return sum(int(r['heapBop'])*int(r['case'].split('/')[-1]) for r in a)
        print(name,i,trial+"/CF allocation ratios by phase",*(round(int(b['heapBop'])/int(a['heapBop']),3)
              for a,b in zip(x,y)),'all',round(total(y)/total(x),3))
