"""Each block includes two baseline copies, carry only and early layout. Use matched
within-block mean costs and include the bypass controls."""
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
            if mode in (0,3):assert row['carries']==row['charge']==row['late']==row['lateBytes']==0
            assert row['shared']==0
            row['shared']=row['reuse']
            assert row['wasted']<=row['opened'] and row['unusedBytes']<=row['earlyBytes']<=row['pageBytes']
            if mode!=2:assert row['opened']==row['earlyBytes']==0
            assert row['late']<=row['matches'] and row['lateBytes']<=row['shared']
            sets[spec][block,mode]=row
            r=None
    assert sets and r is None
    return name,sets
print('cell shape spec mode cpuUSop wallMS p99 packB expandedB sharedB checkedB groups carries matches late charge lateBytes opened wasted pageBytes earlyBytes unusedBytes busy throttleUS diskR')
print('pair shape spec trial/base cpu wall p99 first95 cpuLower expandedDeltaB sharedDeltaB cpuRatios')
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
                div=n if key in ('expanded','static','shared','lateBytes','checked','charge','pageBytes','earlyBytes','unusedBytes') else 1
                return round(median(rows[i,mode][key] for i in range(8))/div,2)
            print('cell',name,spec,mode,*(value(k) for k in 'cpuUSop wallMS p99 packBop expanded shared checked groups carries matches late charge lateBytes opened wasted pageBytes earlyBytes unusedBytes busy throttledUS diskR'.split()))

        for t,c in [('1','03'),('2','03'),('1','0'),('2','3'),('3','0'),('2','1')]:
            def cost(i,a,k):
                return sum(rows[i,int(m)][k] for m in a)/len(a)
            def ratios(k):
                return [cost(i,t,k)/cost(i,c,k) for i in range(8)]
            def diff(k):
                return round(median(cost(i,t,k)-cost(i,c,k) for i in range(8))/n,2)
            cpu=ratios('cpuUSop')
            print('pair',name,spec,f'{t}/{c}',*(round(median(ratios(k)),3) for k in ['cpuUSop','wallMS','p99','first95']),
                  sum(x<1 for x in cpu),diff('expanded'),diff('shared'),','.join(f'{x:.3f}' for x in cpu))
