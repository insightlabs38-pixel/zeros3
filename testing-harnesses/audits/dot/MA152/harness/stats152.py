from pathlib import Path
from statistics import median
import re,sys
d=Path(sys.argv[1])
D={}
for l in (d/'bench.log').read_text().splitlines():
    if l.startswith('BenchmarkMA152/'):
        m=re.match(r'BenchmarkMA152/(\w+)/(\d+)/([\w-]+)-\d+\s+\d+\s+([\d.]+) ns/op\s+([\d.]+) B/op\s+([\d.]+) allocs/op',l)
        assert m,l
        shape,n,kind,*v=m.groups()
        D.setdefault((shape,int(n),kind),[]).append(tuple(map(float,v)))
assert len(D)==35,len(D)
assert {len(v) for v in D.values()}=={4}
print("shape rows variant ns/call paired_t/base B/call allocs/call")
for a,n in sorted({k[:2] for k in D}):
    for v in ('base','single','lean','lazy','all','plan-base','plan-fused'):
        rows=D[a,n,v]
        base=D[a,n,'plan-base' if v.startswith('plan-') else 'base']
        ns,b,alloc=map(median,zip(*rows))
        print(a,n,v,f'{ns:.0f}',f'{median(x[0]/y[0] for x,y in zip(rows,base)):.3f}',f'{b:.0f}',f'{alloc:.0f}')
