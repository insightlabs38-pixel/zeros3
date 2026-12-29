"""CF, CX, CX with a four-group directory. Late and extra overlap.
Expanded + delivered must equal the same logical bytes every turn.
All normalized byte counters are per request. Event counts per turn."""
from itertools import permutations
from pathlib import Path
from statistics import median
import sys
print('row spec turn mode MBs CPUus first95 p99 allocB packB expandedB records checkedB reusedB lateB extraB calls overlap miss clash busy extra promotion late gc pauseUS throttleUS')
for path in sys.argv[1:]:
    lines=Path(path).read_text().splitlines()
    assert lines.count('PASS')==1 and lines[-1].startswith('probe=after')
    sets={}
    accounting={}
    current=None
    for line in lines:
        v=dict(t.split('=',1) for t in line.split() if '=' in t)
        if line.startswith('turn='):
            assert current is None
            current=v
        if line.startswith('cohort='):
            assert v['cohort']==current['spec']
            current['reused']=v['logical']
        if line.startswith(('work calls=','gcRuns=','periods=')):
            current.update(v)
        if not line.startswith('case='):continue
        spec=v['case']
        n=int(spec.split('/')[-1])
        # With no background scrub, the same ranges require the
        # same expanded record lengths, regardless of who decodes.
        total=int(current['expanded'])+int(current['reused'])
        assert accounting.setdefault(spec,total)==total
        rows=sets.setdefault(spec,[])
        assert current['spec']==spec and int(current['turn'])==len(rows)
        mode=current['mode']
        assert int(current['lateBytes'])<=int(current['reused']) and int(current['extraBytes'])<=int(current['reused'])
        if mode=='0':assert current['promotion']==current['late']==current['lateBytes']=='0'
        if mode!='2':assert current['extra']==current['extraBytes']=='0'
        if 'disjoint' in path or spec.startswith('bulk/'):
            assert current['reused']=='0'
        x={k:float(v[k]) for k in ('MBs','cpuUSop','first95','p99','heapBop','packBop')}
        x.update({k:int(current[k])/n for k in ('expanded','records','checked','reused','lateBytes','extraBytes')})
        print('warm' if len(rows)<3 else 'data',spec,len(rows),mode,*(f'{val:.3f}' for val in x.values()),*(current[k] for k in ('calls','overlap','miss','clash','busy','extra','promotion','late','gcRuns','gcPauseUS','throttledUS')))
        rows.append((mode,x))
        current=None
    assert sets and current is None
    for spec,rows in sets.items():
        print('expandedPlusReused',spec,accounting[spec])
        assert len(rows)==21 and [m for m,x in rows[:3]]==list('012')
        blocks=[dict(rows[i:i+3]) for i in range(3,21,3)]
        assert set(tuple(b) for b in blocks)==set(permutations('012'))
        for arm,ref in [('1','0'),('2','0'),('2','1')]:
            for k in ('MBs','cpuUSop','first95','p99','heapBop','packBop','expanded','records'):
                ratios=[b[arm][k]/b[ref][k] for b in blocks if b[ref][k]]
                if not ratios:continue
                assert len(ratios)==6
                print('ratio',spec,arm,ref,k,f'{median(ratios):.4f}',sum(x<1 for x in ratios),sum(x>1 for x in ratios),','.join(f'{x:.4f}' for x in ratios))
