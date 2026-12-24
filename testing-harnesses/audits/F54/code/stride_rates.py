# For the first records of each file: best row-repeat rate (as rxStride), the rate at its row, and the collision rate of
# independent bytes (sum of squared byte frequencies).
import sys, collections
def rates(p, maxR=1024):
    n=len(p); maxR=min(maxR,n//64); step=max(1,(n-maxR)//4096)
    idx=range(maxR,n,step)
    best=(0,0)
    for r in range(2,maxR+1):
        s=sum(1 for i in idx if p[i]==p[i-r])/len(idx)
        if s>best[1]: best=(r,s)
    c=collections.Counter(p); coll=sum((v/n)**2 for v in c.values())
    return best, coll
for f in sys.argv[1:]:
    b=open(f,'rb').read()
    for off in (0, len(b)//2):
        p=b[off:off+65536]
        if len(p)<8192: continue
        (r,s),coll=rates(p)
        print(f"{f.split('/')[-1]:45s} off {off:9d} R {r:5d} rate {s:.3f} collision {coll:.3f} ratio {s/coll:5.1f}")
