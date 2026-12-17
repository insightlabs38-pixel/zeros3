"""Verify all portable identities and compare time/allocation separately."""
import re,statistics,sys
M=("plain", "escaped every 32nd", "all escaped")
for p in sys.argv[1:]:
    d={}
    entries=re.findall(r'MA4826 mode=(\d+) round=(\d+) arm=(\d+) hash_ns=(\d+) allocated=(\d+) digest=([0-9a-f]{64})',open(p).read())
    for m,r,a,t,b,h in entries:
        k=int(m),int(r),int(a)
        assert k not in d,k
        d[k]=int(t),int(b),h
    assert len(d)==len(entries)==36
    print(p)
    for m,name in enumerate(M):
        assert len({d[m,r,a][2] for r in range(4) for a in range(3)})==1
        for a in range(3):
            print(name,a,[statistics.median(x) for x in zip(*(d[m,r,a][:2] for r in range(4)))])
        print("wins vs both controls (elapsed/allocated)",
              [sum(d[m,r,1][i]<min(d[m,r,0][i],d[m,r,2][i]) for r in range(4)) for i in (0,1)])
