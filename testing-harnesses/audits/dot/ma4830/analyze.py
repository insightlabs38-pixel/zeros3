import re,statistics,sys
for p in sys.argv[1:]:
    d={}
    r=re.findall(r'MA4830 mode=(\d+) round=(\d+) arm=(\d+) hash_ns=(\d+) allocated=(\d+) digest=([0-9a-f]{64})',open(p).read())
    for m,k,a,t,b,h in r:
        x=(int(m),int(k),int(a));assert x not in d,x
        d[x]=(int(t),int(b),h)
    assert len(d)==len(r)==48
    print(p)
    for m in range(3):
        assert len({d[m,k,a][2] for k in range(4) for a in range(4)})==1
        print(m,[[statistics.median(v) for v in zip(*(d[m,k,a][:2] for k in range(4)))] for a in range(4)])
        print("certified wins vs stock (elapsed/allocated)",
              [sum(d[m,k,3][j]<d[m,k,0][j] for k in range(4)) for j in (0,1)])
