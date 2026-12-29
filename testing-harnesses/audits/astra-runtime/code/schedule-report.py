"""Six orders after warmup. Logical slice capacity excludes the schedule's
32 x five words of stack and the decoder's common fixed state."""
from statistics import median
from pathlib import Path
from itertools import permutations
import sys
lines=Path(sys.argv[1]).read_text().splitlines()
assert lines[-1].startswith('probe=after')
cells={}
arms=['base','replay','scheduled']
for line in lines:
    row=dict(x.split('=',1) for x in line.split() if '=' in x)
    if 'file' in row:
        key=Path(row['file']).name,row['width']
        assert key not in cells
        cells[key]=[]
    if 'arm' in row:
        assert int(row['turn'])==len(cells[key])
        cells[key].append(row)
assert len(cells)==6
for key,rows in cells.items():
    assert len(rows)==21 and len({r['bytes'] for r in rows})==1
    blocks=[rows[i:i+3] for i in range(3,21,3)]
    assert {tuple(r['arm'] for r in b) for b in blocks}==set(permutations(arms))
    print(*key,'scratch',*[int(r['scratch']) for r in rows[:3]],'maxAlloc',max(int(r['allocB']) for r in rows))
    for field in ('cpuNSB','wallNSB'):
        for a,b in [('scheduled','base'),('scheduled','replay'),('replay','base')]:
            vs=[{r['arm']:float(r[field]) for r in block} for block in blocks]
            ratios=[v[a]/v[b] for v in vs]
            print(*key,field,a+'/'+b,'median',round(median(ratios),3),'all',*[round(x,3) for x in ratios])
