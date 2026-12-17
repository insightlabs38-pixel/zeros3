"""Analyze complete paired signed show controls, including framing metadata."""
import re, sys
from statistics import median
for path in sys.argv[1:]:
    r = re.findall(r'MA4824 paged=(false|true) n=(\d+) round=(\d+) arm=(\d+) wire=(\d+) declared=(-?\d+) process_alloc=(\d+) ns=(\d+) sha=([0-9a-f]{64})',open(path).read())
    d={}
    for p,n,k,a,w,l,b,t,h in r:
        key=p,int(n),int(k),int(a)
        assert key not in d,key
        d[key]=(int(w),int(l),int(b),int(t),h)
    assert len(d)==len(r)==54
    print(path)
    for p in ("false","true"):
        for n in (0,64,24000):
            all_samples=[d[p,n,k,a] for k in range(3) for a in range(3)]
            assert len({x[0] for x in all_samples})==len({x[1] for x in all_samples})==len({x[4] for x in all_samples})==1
            for index in range(3):
                rows=[d[p,n,k,index] for k in range(3)]
                print(p,n,index,"median(wire, declared, heap bytes, ns)",
                      [median(x) for x in zip(*(a[:4] for a in rows))])
            print("wins vs both controls (allocation/elapsed)",
                  [sum(d[p,n,k,1][i]<min(d[p,n,k,0][i],d[p,n,k,2][i]) for k in range(3)) for i in (2,3)])
