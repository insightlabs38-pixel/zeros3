"""Per-triplet comparisons. All ratios use corresponding BJ except the final
column which prices adding slots directly against BR. Include all blocks
after the designated warm triplet. No correction for guest CPU steal."""
from itertools import permutations
from pathlib import Path
from statistics import median
import sys
arms=('BJ','BR','AXG')
for name in sys.argv[1:]:
    lines=Path(name).read_text().splitlines()
    group=lines[0].split('=')[1]
    assert lines.count('PASS')==1
    blocks=[{} for _ in range(7)]
    row=None
    for line in lines:
        v=dict(x.split('=',1) for x in line.split() if '=' in x)
        if line.startswith('block='):
            assert row is None
            b=blocks[int(v['block'])]
            mode=v['arm']
            assert len(b)==int(v['position']) and mode not in b
            b[mode]=row={}
        elif line.startswith('ticks='):
            row['steal']=100*int(v['steal'])/int(v['ticks'])
        elif line.startswith('grants='):
            assert (int(v['grants'])>0)==(mode=='AXG')
            assert mode!='BJ' or int(v['routedB'])==0
            events=v
        elif line.startswith('paced='):
            for k in ['p99','completed','outstanding']:
                row[v['paced']+k]=int(v[k])
        elif line.startswith('case='):
            n=int(v['case'].split('/')[-1])
            row.update({k:float(v[k]) for k in 'MBs cpuUSop first95 p95 p99 heapBop packBop'.split()})
            for k in ('routedB','grants','waited','waitNs'):
                row[k]=int(events[k])/n
            row=None
    blocks=blocks[1:]
    assert row is None and set(map(tuple,blocks))==set(permutations(arms))
    print(group,'field BJ BR AXG BR/BJ AXG/BJ AXG/BR perBlockBR/BJ')
    for k in blocks[0]['BJ']:
        def ratio(a,b):
            if not all(r[b][k] for r in blocks):return []
            return [r[a][k]/r[b][k] for r in blocks]
        def fmt(v):return f'{v:.4g}'
        def middle(v):return fmt(median(v)) if v else '-'
        print(group,k,*(middle([r[a][k] for r in blocks]) for a in arms),middle(ratio('BR','BJ')),middle(ratio('AXG','BJ')),middle(ratio('AXG','BR')),','.join(map(fmt,ratio('BR','BJ'))) or '-')
