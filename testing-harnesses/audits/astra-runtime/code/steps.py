"""Keep repeated specs distinct by ordinal. Compare consecutive opposite
order blocks, check the physical fixture and the selected process shape,
and show each pair separately. Process counters include any side work.
Traffic is pack file ReadAt, not block-device traffic. No filtering."""
from pathlib import Path
from collections import defaultdict
import sys
control=sys.argv[1]
# Only the explicitly selected S control may differ in worker count.
serial=sys.argv[2]=='--serial-control'
print('group step case pair ref arm rate cpu first95 p99 alloc pack deltaSharedMB ctlSharedMB trialSharedMB stealPct probesMS throttlePct ctlPaced trialPaced')
for p in sys.argv[2+int(serial):]:
    arm=None
    runs=defaultdict(list)
    for line in Path(p).read_text().splitlines():
        v=dict(t.split('=',1) for t in line.split() if '=' in t)
        if line.startswith('arm='):
            assert arm is None
            arm=v
            cells=[]
            shape=[]
            pace=[]
            samples=[]
            shared=None
            ok=False
        elif line.startswith(('pack raw=','origin=')):
            if serial and line.startswith('origin='):
                assert v['workers'].isdigit() and line.endswith(' workers='+v['workers'])
                if arm['arm']=='S':
                    assert v['workers']=='1'
                    line=line.rsplit(' workers=',1)[0]
                else:assert int(v['workers'])>=2
            shape.append(line)
        elif line.startswith('cohort='):
            assert shared is None
            shared=v
        elif line.startswith('periods='):
            throttle=int(v['throttled'])*100/max(1,int(v['periods']))
        elif line.startswith('paced='):
            pace.append(v['paced']+'@'+v['completed']+'/'+v['scheduled']+'@'+v['p99'])
        elif line.startswith('case='):
            assert shared and shared['cohort']==v['case']
            cells.append(dict(v,pace=','.join(pace) or '-',throttle=throttle,
                shared=int(shared['logical'])/int(v['case'].split('/')[-1].split('+')[0])/1e6))
            pace=[]
            shared=None
        elif line=='PASS':
            ok=True
        elif line.startswith('guestCPUs='):
            steal=int(v['stealTicks'])*100/int(v['ticks'])
        elif line.startswith('probe='):
            samples.append(float(v['cpuMS']))
            if v['probe']=='after':
                assert ok and len(samples)==2 and len(shape)==2 and cells and not pace and shared is None
                runs[arm['arm']].append((arm['set'],shape,cells,steal,sum(samples)/2))
                arm=None
    assert arm is None and len(runs)>1 and control in runs
    for name,seq in runs.items():
        if name==control:continue
        for j,(a,b) in enumerate(zip(runs[control],seq,strict=True),1):
            if serial and name=='S':
                assert a[0]==b[0] and a[1][0].rsplit(' workers=',1)[0]==b[1][0] and a[1][1:]==b[1][1:]
            else:assert a[:2]==b[:2],(a[:2],b[:2])
            for i,(x,y) in enumerate(zip(a[2],b[2],strict=True),1):
                assert x['case']==y['case']
                fields='MBs cpuUSop first95 p99 heapBop packBop'.split()
                def ratio(k):
                    return f'{float(y[k])/float(x[k]):.3f}' if float(x[k]) else '-'
                def pair(x,y):
                    return f'{x:.1f},{y:.1f}'
                print(a[0],i,x['case'],j,control,name,*(ratio(k) for k in fields),
                    f"{y['shared']-x['shared']:.3f}",f"{x['shared']:.3f}",f"{y['shared']:.3f}",
                    pair(a[3],b[3]),pair(a[4],b[4]),pair(x['throttle'],y['throttle']),x['pace'],y['pace'])
