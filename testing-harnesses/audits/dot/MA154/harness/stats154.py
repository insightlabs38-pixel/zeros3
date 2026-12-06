from pathlib import Path
from statistics import median
import re,sys
f=Path(sys.argv[1]); cells={}
for l in f.read_text().splitlines():
    if l.startswith('BenchmarkMA154/'):
        m=re.match(r'BenchmarkMA154/([\w-]+)/([\w-]+)/(\w+)-\d+\s+\d+\s+([\d.]+) ns/op\s+([\d.]+) B/op\s+([\d.]+) allocs/op',l)
        assert m,l
        a,k,c,*xs=m.groups()
        cells.setdefault((a,c,k),[]).append(tuple(map(float,xs)))
assert {len(v) for v in cells.values()}=={4}
print("shape state arm ns/call paired_t/base allocated_B allocs")
for (a,c,k),rows in sorted(cells.items()):
    ns,b,n=map(median,zip(*rows))
    base=cells[a,c,'base']
    ratio=median(x[0]/y[0] for x,y in zip(rows,base))
    print(a,c,k,f'{ns:.0f}',f'{ratio:.3f}',f'{b:.0f}',f'{n:.0f}')
