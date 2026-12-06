from pathlib import Path
from statistics import median
import sys
p=Path(sys.argv[1]); d={}; hash={}
for f in sorted(p.glob('frozen-*[0-9].log')):
    _,v,c=f.stem.split('-'); c=int(c)
    for l in f.read_text().splitlines():
        if l.startswith('EXACTHASH153\t'):
            _,shape,n,packs,h=l.split()
            hash.setdefault(shape,set()).add((int(n),int(packs),h))
        if l.startswith('EXACTPLAN153\t'):
            _,shape,r,n,*xs=l.split()
            k=shape,v,c,int(r)
            assert k not in d
            d[k]=tuple(int(x)/int(n) for x in xs)
assert len(d)==120,(len(d),len(hash))
assert all(len(h)==1 for h in hash.values())
print("native shape digests packs old_ns new_ns paired_t/base old_B new_B old_alloc new_alloc plan_hash")
for shape,h in sorted(hash.items()):
    rows=[[d[shape,v,c,r] for c in range(1,5) for r in range(5)] for v in ('base','table')]
    a,b=[list(map(median,zip(*x))) for x in rows]
    ratio=median(y[0]/x[0] for x,y in zip(*rows))
    n,packs,sha=next(iter(h))
    print(shape,n,packs,int(a[0]),int(b[0]),f'{ratio:.3f}',int(a[1]),int(b[1]),int(a[2]),int(b[2]),sha)
