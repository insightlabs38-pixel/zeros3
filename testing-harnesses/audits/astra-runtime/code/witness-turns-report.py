"""Separate the two factors. Costs include clients. No block removed.
Compare matched transfers and movement in actual shared bytes alongside
timing. A new join after transfer is not necessarily saved work."""
from pathlib import Path
from statistics import median
from collections import defaultdict
import sys
def read(path):
    r=None
    sets=defaultdict(dict)
    lines=Path(path).read_text().splitlines()
    assert lines.count('PASS')==1 and lines[-1].startswith('probe=after')
    for line in lines:
        v=dict(t.split('=',1) for t in line.split() if '=' in t)
        if line.startswith('diagnostic='):name=v['diagnostic']
        if line.startswith('block='):
            assert r is None
            r=v
        if line.startswith('cohort='):
            assert v['cohort']==r['spec']
            r['shared']=v['logical']
        if line.startswith(('work calls=','periods=')):r.update(v)
        if line.startswith('case='):
            spec=v.pop('case')
            assert r.pop('spec')==spec
            block,mode,turn=[int(r.pop(q)) for q in ('block','mode','turn')]
            assert '0132 1203 2310 3021 2310 3021 0132 1203'.split()[block][turn]==str(mode)
            assert (block,mode) not in sets[spec]
            row={k:float(val) for k,val in {**r,**v}.items()}
            if mode<2:assert row['transfers']==row['late']==row['sharedLate']==0
            assert 0<=row['static']<=row['expanded'] and 0<=row['sharedLate']<=row['shared']
            sets[spec][block,mode]=row
            r=None
    assert sets and r is None
    return name,sets
print('cell shape spec mode cpuUSop wallMS p99 packB expandedB staticB sharedB lateB checkedB transfers late busy throttleUS diskR')
print('pair shape spec trial/base cpu wall p99 cpuLower cpuFirst cpuLast expandedDeltaB sharedDeltaB cpuRatios')
for path in sys.argv[1:]:
    name,sets=read(path)
    for spec,rows in sets.items():
        assert len(rows)==32
        n=int(spec.split('/')[-1])
        if spec.startswith('exe/'):
            totals={a['expanded']+a['shared']+a['raw'] for a in rows.values()}
            assert len(totals)==1,(name,spec,totals)
        for mode in range(4):
            def value(key):
                div=n if key in ('expanded','static','shared','sharedLate','checked') else 1
                return round(median(rows[i,mode][key] for i in range(8))/div,2)
            print('cell',name,spec,mode,*(value(k) for k in 'cpuUSop wallMS p99 packBop expanded static shared sharedLate checked transfers late busy throttledUS diskR'.split()))
        for t,c in [(1,0),(2,0),(3,2),(3,1),(3,0)]:
            def ratios(k):
                return [rows[i,t][k]/rows[i,c][k] for i in range(8)]
            def diff(k):
                return round(median(rows[i,t][k]-rows[i,c][k] for i in range(8))/n,2)
            cpu=ratios('cpuUSop')
            order='0132 1203 2310 3021 2310 3021 0132 1203'.split()
            def byorder(first):
                return round(median(q for p,q in zip(order,cpu) if (p.index(str(t))<p.index(str(c)))==first),3)
            print('pair',name,spec,f'{t}/{c}',*(round(median(ratios(k)),3) for k in ['cpuUSop','wallMS','p99']),
                  sum(x<1 for x in cpu),byorder(True),byorder(False),diff('expanded'),diff('shared'),','.join(f'{x:.3f}' for x in cpu))
