from pathlib import Path
from statistics import median
import sys
m={}; sc=("short","raw","blocked","mixed","long")
vs=("base","scratch","validation","flat","all","skip")
for l in Path(sys.argv[1]).read_text().splitlines():
    if l.startswith("ROT150\t"):
        _,shape,src,cohort,var,n,ns,b,c=l.split("\t")
        key=(shape,src,var,int(cohort)//2)
        assert key not in m
        m[key]=tuple(int(x)/int(n) for x in (ns,b,c))
assert len(m)==360
print("fixture reader variant ns/pack paired time/base p25 p75 B/pack allocs/pack")
for s in sc:
    for location in ("memory","file"):
        base=[m[s,location,"base",j][0] for j in range(6)]
        for v in vs:
            each=[m[s,location,v,j] for j in range(6)]
            ns,b,c=map(median,zip(*each))
            ratios=sorted(x[0]/y for x,y in zip(each,base))
            print(s,location,v, f"{ns:.0f}", f"{median(ratios):.3f}",
                  f"{ratios[1]:.3f}",f"{ratios[4]:.3f}",f"{b:.0f}",f"{c:.0f}")
