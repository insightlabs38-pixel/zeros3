"""Adjacent blocks, one process per arm, three rotations. A process starts
with a reopened store, then the exact same requested offsets. The history
side work is paced and continues to be counted in the process CPU total."""
import sys
from pathlib import Path
from statistics import median
runs=[]
print('order arm step case MBs cpuUSop first95 p99 heapBop packBop preads gc pauses throttlePct shares sharedBytes history99 doneFrac tiny99 doneFrac stealPct probeMS')
for path in sys.argv[1:]:
    cells=[]
    lines=Path(path).read_text().splitlines()
    assert lines.count('PASS')==1
    for line in lines:
        v=dict(i.split('=',1) for i in line.split() if '=' in i)
        if line.startswith('arm='): arm=v['arm']
        if line.startswith('cohort='):
            r=dict(shares=int(v['groups']),shared=int(v['logical']))
        if line.startswith('paced='):
            r[v['paced']]=int(v['p99'])
            r[v['paced']+'Done']=int(v['completed'])/int(v['scheduled'])
        if line.startswith('gcRuns='):
            r.update(gc=int(v['gcRuns']),pauses=int(v['gcPauseUS']))
        if line.startswith('periods='):
            r['throttle']=int(v['throttled'])*100/max(1,int(v['periods']))
        if line.startswith('case='):
            assert v['case']==('bulk' if len(cells)==2 else 'exe')+'/4673/3/118'
            r.update({k:float(v[k]) for k in 'MBs cpuUSop first95 p99 heapBop packBop preads'.split()})
            cells.append(r)
        if line.startswith('probe=before'): pre=float(v['cpuMS'])
        if line.startswith('probe=after'): post=float(v['cpuMS'])
        if line.startswith('guestCPUs='): steal=100*int(v['stealTicks'])/int(v['ticks'])
    assert len(cells)==4 and lines[-1].startswith('probe=after')
    for j,r in enumerate(cells):
        r.update(steal=steal,ref=(pre+post)/2)
        print(len(runs),arm,j,'raw' if j==2 else 'exe',*[f'{r[k]:.6g}' for k in 'MBs cpuUSop first95 p99 heapBop packBop preads gc pauses throttle shares shared long-hist4 long-hist4Done tiny tinyDone steal ref'.split()])
    runs.append((arm,cells))
blocks=[dict(runs[i:i+3]) for i in range(0,len(runs),3)]
assert len(blocks)==3 and all(set(b)=={'BR','CD','CE'} for b in blocks)
assert all(len(set(col))==3 for col in zip(*blocks))
print('arm baseline step field medianRatio belowOne aboveOne ratios')
for a,ref in [('CD','BR'),('CE','BR'),('CE','CD')]:
    for j in range(4):
        for k in 'MBs cpuUSop first95 p99 heapBop packBop long-hist4 tiny ref'.split():
            rat=[b[a][j][k]/b[ref][j][k] for b in blocks]
            print(a,ref,j,k,f'{median(rat):.4f}',sum(x<1 for x in rat),sum(x>1 for x in rat),','.join(f'{x:.4f}' for x in rat))
