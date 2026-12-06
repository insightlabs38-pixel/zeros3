from pathlib import Path
from statistics import median
import sys
P=Path(sys.argv[1]); d={}
for l in P.read_text().splitlines():
    if l.startswith('ROT154\t'):
        _,shape,warm,rep,k,calls,ns,b,a=l.split()
        idx=shape,warm,int(rep),k
        assert idx not in d
        d[idx]=tuple(int(x)/int(calls) for x in (ns,b,a))
assert len(d)==320,len(d)
print("shape warm arm ns/call median paired t/base B/call allocations/call")
for shape,warm in sorted({k[:2] for k in d}):
    base=[d[shape,warm,r,'base'] for r in range(8)]
    for k in ('base','all','front','front-proof'):
        rows=[d[shape,warm,r,k] for r in range(8)]
        ns,b,a=map(median,zip(*rows))
        q=median(x[0]/y[0] for x,y in zip(rows,base))
        print(shape,warm,k,f'{ns:.0f}',f'{q:.3f}',f'{b:.0f}',f'{a:.0f}')
