from pathlib import Path
from statistics import median
import sys
p=Path(sys.argv[1]); d={}; c={}
for l in p.read_text().splitlines():
    if l.startswith('CALLS153\t'):
        _,name,n,q,steps,packs=l.split()
        c[name]=int(n),int(q),int(steps),int(packs)
    if l.startswith('PLAN153\t'):
        _,name,rep,v,*x=l.split()
        k=name,int(rep),v
        assert k not in d
        d[k]=tuple(map(int,x))
vs=tuple(v for v in ('hex','hex-pairs','freeze','slots','hex-lib-hook','hex-table4') if any(k[2]==v for k in d))
assert len(d)==len(c)*12*len(vs) and len(c) in (2,3),(len(d),len(c))
print("shape targets probes probes/key steps packs")
for n,(t,q,steps,packs) in c.items():
    print(n,t,q,f'{q/t:.2f}',steps,packs)
print("shape variant median_setup_ns median_plan_ns paired_t/base allocated_B allocs")
for name in c:
    base=[d[name,i,'hex'] for i in range(12)]
    for v in vs:
        rows=[d[name,i,v] for i in range(12)]
        u,t,b,a=map(median,zip(*rows))
        print(name,v,int(u),int(t),f'{median(x[1]/y[1] for x,y in zip(rows,base)):.3f}',int(b),int(a))
