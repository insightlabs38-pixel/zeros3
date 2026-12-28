"""BR, BV, CB, CC signed receipts. Logical and credit count work issued,
including speculative runs. Neither is a footprint measurement."""
from pathlib import Path
from statistics import median
from itertools import permutations
import sys
for f in sys.argv[1:]:
    runs=[]
    arm=None
    for line in Path(f).read_text().splitlines():
        v=dict(i.split('=',1) for i in line.split() if '=' in i)
        if line.startswith('arm='):
            assert arm is None
            arm=v['arm']
            group=v['set']
            rows={}
        if line.startswith('cohort='):
            c=v
        if line.startswith('case='):
            n=int(v['case'].split('/')[-1])
            assert arm and c['cohort']==v['case'] and c['shares']==c['capacities']=='0'
            row={k:float(v[k]) for k in ('MBs','cpuUSop','first95','p99','heapBop','packBop','preads')}
            row['cpus']=row['cpuUSop']*n/1000/float(v['wallMS'])
            row.update({k:int(c[k])/n for k in ('groups','logical','charged','refused')})
            if arm in ('BR','BV') or v['case'].startswith('bulk/'):
                assert not any(row[k] for k in ('groups','logical','charged','refused'))
            if arm=='CC':assert int(c['charged'])==1048576*int(c['groups'])
            assert v['case'] not in rows
            rows[v['case']]=row
        if line=='PASS':
            assert arm and rows
            runs.append((arm,rows))
            arm=None
    assert not arm and len(runs)==(16 if group=='solo' else 8)
    blocks=[dict(runs[j:j+4]) for j in range(0,len(runs),4)]
    assert all(set(b)=={'BR','BV','CB','CC'} for b in blocks)
    if group=='solo':
        assert all(len(set(col))==4 for col in zip(*blocks))
        assert {(a,b) for r in blocks for a,b in zip(r,list(r)[1:])}==set(permutations(blocks[0],2))
    print('group case block arm',*row)
    for i,(arm,cases) in enumerate(runs):
        for spec,r in cases.items():print(group,spec,i//4,arm,*[f'{v:.5g}' for v in r.values()])
    print('group case arm control field medianRatio belowOne aboveOne ratios')
    for spec in rows:
        for arm,control in [('BV','BR'),('CB','BR'),('CC','BR'),('CB','BV'),('CC','BV'),('CC','CB')]:
            for field in ('MBs','cpuUSop','cpus','first95','p99','heapBop','packBop'):
                if any(b[control][spec][field]==0 for b in blocks):continue
                ratios=[b[arm][spec][field]/b[control][spec][field] for b in blocks]
                print(group,spec,arm,control,field,f'{median(ratios):.5g}',sum(v<1 for v in ratios),sum(v>1 for v in ratios),','.join(f'{v:.5g}' for v in ratios))
