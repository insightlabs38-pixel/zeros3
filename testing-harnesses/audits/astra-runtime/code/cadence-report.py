"""Where does demand execution lose potential matches? Raw counts for
the six measured turns in each mode. Drains include subsequent decisions
after taking a projection. Peers are hints, never evidence of equality."""
from pathlib import Path
from collections import defaultdict
import sys
print('group case mode requests pipes drains hints offers joins bookedB deliveredToPipeB deliveredToSerialB betweenPipesB')
for path in sys.argv[1:]:
    groups=defaultdict(list)
    lines=Path(path).read_text().splitlines()
    assert lines.count('PASS')==1 and lines[-1].startswith('probe=after')
    for line in lines:
        v=dict(t.split('=',1) for t in line.split() if '=' in t)
        if line.startswith('diagnostic='):name=v['diagnostic']
        if line.startswith('turn='):row=v.copy()
        if line.startswith(('work ','cohort=')):row.update(v)
        if not line.startswith('case='):continue
        assert v['case']==row['spec']==row['cohort']
        keys='pipes drains peers shares refused capacities toPipe toSerial between'.split()
        vals=[int(row[k]) for k in keys]
        assert vals[1]>=vals[2]>=vals[3]>=vals[4]>=0
        assert row['mode']=='1' or not any(vals[3:])
        assert row['mode']!='2' or not any(vals)
        assert vals[6]+vals[8]<=vals[5]
        if int(row['turn'])>=3:
            groups[v['case'],row['mode']].append(vals)
    assert groups
    for (spec,mode),rows in groups.items():
        assert len(rows)==6
        print(name,spec,mode,6*int(spec.split('/')[-1]),*map(sum,zip(*rows)))
