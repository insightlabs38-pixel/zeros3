"""Summarize server encode + common hash sink from complete logs."""
from statistics import median
import re,sys
for path in sys.argv[1:]:
    d={}
    rx=r'MA4820 n=(\d+) round=(\d+) arm=(\d+) wire=(\d+) encode_ns=(\d+) allocated=(\d+) digest=([0-9a-f]{64})'
    for n,r,a,w,t,b,digest in re.findall(rx,open(path).read()):
        k=(int(n),int(r),int(a))
        assert k not in d,k
        d[k]=(int(w),int(t),int(b),digest)
    assert len(d)==24
    print(path)
    for n in (40000,150000):
        group=[d[n,r,a] for r in range(4) for a in range(3)]
        assert len({x[0] for x in group})==len({x[3] for x in group})==1
        for a in (0,1,2):
            print(n,a,[median(x) for x in zip(*(d[n,r,a][:3] for r in range(4)))])
        print("wins vs both (elapsed, allocated)",
              [sum(d[n,r,1][i]<min(d[n,r,0][i],d[n,r,2][i]) for r in range(4)) for i in (1,2)])
