"""All cells retained. No scaling for steal. Raw and warmup rows precede
descriptive paired ratios, excluding only the predeclared warmup quartet."""
from itertools import permutations
from pathlib import Path
from statistics import median
import sys
def fmt(v):return f'{v:.5g}'
for path in sys.argv[1:]:
    lines=Path(path).read_text().splitlines()
    assert lines.count('PASS')==1
    group=lines[0].split('=')[1]
    blocks=[{} for j in range(5)]
    cur=None
    for line in lines:
        v=dict(t.split('=',1) for t in line.split() if '=' in t)
        if line.startswith('block='):
            assert cur is None
            block=blocks[int(v['block'])]
            arm=v['arm']
            assert int(v['position'])==len(block) and arm not in block
            cur={}
        if line.startswith(('ticks=','cohort=','periods=')):
            cur.update(v)
        if line.startswith('paced='):
            cur[v['paced']+'Scheduled99']=float(v['p99'])
            cur[v['paced']+'Fraction']=float(v['completed'])/int(v['scheduled'])
        if line.startswith('case='):
            assert cur['cohort']==v['case']
            n=int(v['case'].split('/')[-1])
            row={k:float(v[k]) for k in ('MBs','cpuUSop','first95','p99','heapBop','packBop','preads')}
            row.update({k:int(cur[k])/n for k in ('expanded','roll','groups','shares','logical','charged','refused')})
            row['stealPct']=100*int(cur['steal'])/int(cur['ticks'])
            row['throttlePct']=100*int(cur['throttled'])/max(1,int(cur['periods']))
            if group in ('ordinary','solo'):
                row.update({x:cur[x] for x in ('tinyScheduled99','tinyFraction','mediumScheduled99','mediumFraction')})
            if arm in ('BR','BV','CB','CW'):assert not row['groups'] and not row['shares']
            if group=='raw':assert not any(row[k] for k in ('expanded','roll','groups','shares'))
            block[arm]=row
            cur=None
    assert cur is None and all(len(b)==4 for b in blocks)
    seq=[tuple(b) for b in blocks[1:]]
    assert all(len(set(col))==4 for col in zip(*seq))
    assert {(a,b) for row in seq for a,b in zip(row,row[1:])}==set(permutations(seq[0],2))
    print('group block arm',*row)
    for j,b in enumerate(blocks):
        for k,r in b.items():print(group,j,k,*map(fmt,r.values()))
    print('group arm control field medianRatio belowOne aboveOne ratios')
    x,y=('CW','CB') if 'CB' in blocks[0] else ('BX','CA')
    for arm,ref in [('BV','BR'),(x,'BR'),(y,'BR'),(y,x),(y,'BV')]:
        for k in ('MBs','cpuUSop','first95','p99','packBop','expanded','heapBop','stealPct','tinyScheduled99','tinyFraction','mediumScheduled99','mediumFraction'):
            if k not in row:continue
            if any(b[ref][k]==0 for b in blocks[1:]):continue
            ratios=[b[arm][k]/b[ref][k] for b in blocks[1:]]
            print(group,arm,ref,k,fmt(median(ratios)),sum(v<1 for v in ratios),sum(v>1 for v in ratios),','.join(map(fmt,ratios)))
