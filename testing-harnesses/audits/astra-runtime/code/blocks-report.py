"""Adjacent balanced controls, no dropped cells or host normalization."""
from pathlib import Path
from statistics import median
from itertools import permutations
import sys
for f in sys.argv[1:]:
    lines=Path(f).read_text().splitlines()
    assert lines.count('PASS')==1
    group=lines[0].split('=')[1]
    blocks=[{} for _ in range(7)]
    row=None
    for line in lines:
        v=dict(s.split('=',1) for s in line.split() if '=' in s)
        if line.startswith('block='):
            assert row is None
            b=blocks[int(v['block'])]
            mode=v['arm']
            assert mode not in b and int(v['position'])==len(b)
            b[mode]=row={}
        elif line.startswith('ticks='):
            row['steal']=100*int(v['steal'])/int(v['ticks'])
        elif line.startswith('rolling='):
            assert int(v['live'])==0 and (int(v['started'])>0)==(mode=='roll')
        elif line.startswith('capacity='):
            assert v['mode']==mode and not any(int(v[k]) for k in ('endB','endTasks','endHeld'))
            row['peakMiB']=int(v['peakB'])/(1<<20)
        elif line.startswith('paced='):
            row[v['paced']+'Scheduled99']=int(v['p99'])
            row[v['paced']+'Pending']=int(v['outstanding'])
        elif line.startswith('case='):
            row.update({k:float(v[k]) for k in 'MBs cpuUSop first95 p95 p99 heapBop packBop preads'.split()})
            row=None
    blocks=blocks[1:]
    assert row is None and {tuple(b) for b in blocks}==set(permutations(('base','wave','roll')))
    print(group,'field baseMedian waveMedian rollMedian waveToBase rollToBase rollByBlock')
    for k in blocks[0]['base']:
        def values(arm):
            return [b[arm][k] for b in blocks]
        def fmt(n):return f'{n:.4g}'
        def relative(arm):return [a/c for a,c in zip(values(arm),values('base')) if c]
        def ratio(arm):
            x=relative(arm)
            return fmt(median(x)) if len(x)==6 else '-'
        print(group,k,*(fmt(median(values(m))) for m in ('base','wave','roll')),ratio('wave'),ratio('roll'),','.join(map(fmt,relative('roll'))) if all(values('base')) else '-')
