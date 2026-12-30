"""Each process has three warmup sequences then all six arm orders.
Accumulate bytes across the entire sequence including the last range.
Input and arena are fresh capacities, without Go allocator rounding.
Heap includes other Go work. None is an estimate of peak RSS."""
import sys
from pathlib import Path
from collections import defaultdict
from statistics import median

def report(path):
    lines=Path(path).read_text().splitlines()
    assert lines.count('PASS')==1 and lines[-1].startswith('probe=after')
    totals=defaultdict(lambda:defaultdict(float))
    modes=[]
    for line in lines:
        v=dict(t.split('=',1) for t in line.split() if '=' in t)
        if line.startswith('diagnostic='): name=v['diagnostic']
        if line.startswith('turn='):
            turn=int(v['turn'])
            assert len(modes)==3*turn+int(v['step'])
            modes.append(int(v['mode']))
            spec=v['spec']
            r=totals[turn]
        if line.startswith('bank '):
            for k in 'freshInput freshArena needFresh small totalCap'.split():
                r[k]+=int(v[k])
            r['slack']+=int(v['totalCap'])-int(v['arena'])-int(v['input'])
        if line.startswith('gcRuns='):r['collections']+=int(v['gcRuns'])
        if line.startswith('case='):
            assert spec==v['case']
            n=int(spec.split('/')[-1])
            r['count']+=1
            for k in 'heapBop cpuUSop packBop preads'.split():r[k]+=float(v[k])*n
            for k in 'diskR diskW wallMS'.split():r[k]+=float(v[k])
    assert modes==[int(c) for c in '012012120201210102021' for _ in range(3)]
    assert len(totals)==21 and all(r['count']==3 for r in totals.values())
    fields='heapBop cpuUSop packBop preads wallMS freshInput freshArena needFresh small totalCap slack collections diskR diskW'.split()
    for k in fields:
        series={i:[] for i in range(3)}
        for j in range(3,21,3):
            for t in range(j,j+3):series[modes[3*t]].append(totals[t][k])
        print(name,k,'sequence totals medians',*(round(median(a),2) for a in series.values()))
        if min(series[0])>0:
            for i in (1,2):
                xs=[x/y for x,y in zip(series[i],series[0])]
                print(name,k,str(i)+'/0',round(median(xs),3),'all',*(round(x,3) for x in xs))
for f in sys.argv[1:]:report(f)
