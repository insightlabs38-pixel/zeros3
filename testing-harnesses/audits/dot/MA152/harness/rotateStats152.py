from pathlib import Path
from statistics import median
import sys
d=Path(sys.argv[1]); s={}
for l in (d/'rotate.log').read_text().splitlines():
    if l.startswith('ROT152\t'):
        _,shape,ni,opt,rep,fuse,n,ns,b,a,action=l.split('\t')
        k=shape,int(ni),opt,int(rep),fuse
        assert k not in s
        s[k]=(*[int(x)/int(n) for x in (ns,b,a)],action)
assert len(s)==200
print("shape rows compress paired_t/base old_ns fused_ns old_B fused_B old_alloc fused_alloc action")
for shape,n,opt in sorted({k[:3] for k in s}):
    a=[s[shape,n,opt,j,'false'] for j in range(10)]
    b=[s[shape,n,opt,j,'true'] for j in range(10)]
    assert len({x[3] for x in a+b})==1
    ratio=median(y[0]/x[0] for x,y in zip(a,b))
    time0,byte0,alloc0=map(median,zip(*(x[:3] for x in a)))
    time1,byte1,alloc1=map(median,zip(*(x[:3] for x in b)))
    print(shape,n,opt,f'{ratio:.3f}',*(f'{z:.0f}' for z in (time0,time1,byte0,byte1,alloc0,alloc1)),a[0][3])
