# Distinct pages that the out-lists of a vertex, then of its neighbours, touch: lists laid out in the order of the numbers. DF261.
import gzip,sys,numpy as np
from collections import deque
def load(p):
    return np.loadtxt(gzip.open(p),dtype=np.int64,comments='#',usecols=(0,1))
def csr(a,b,n):
    o=np.lexsort((b,a)); d=np.bincount(a,minlength=n); return np.concatenate([[0],np.cumsum(d)]),b[o]
for p in sys.argv[1:]:
    e=load(p); ids,inv=np.unique(e,return_inverse=True); inv=inv.reshape(e.shape); n=len(ids); m=len(e)
    a,b=inv[:,0],inv[:,1]; op,ol=csr(a,b,n); ip,il=csr(b,a,n)
    num=np.full(n,-1); c=0
    for s in range(n):
        if num[s]>=0: continue
        num[s]=c;c+=1;q=deque([s])
        while q:
            v=q.popleft()
            for l in (ol[op[v]:op[v+1]],il[ip[v]:ip[v+1]]):
                for x in l[num[l]<0]:
                    if num[x]<0: num[x]=c;c+=1;q.append(x)
    rng=np.random.default_rng(1)
    for name,f in (("id",np.arange(n)),("walk",num),("random",rng.permutation(n))):
        A,B=f[a],f[b]; P,L=csr(A,B,n)
        for per in (1000,4000):     # edges of a page
            hops=[]
            for v in rng.choice(np.flatnonzero(np.diff(P)),2000):
                nb=np.unique(L[P[v]:P[v+1]]); nb=nb[P[nb+1]>P[nb]]
                hops.append(len(np.unique(P[nb]//per)) if len(nb) else 0)
            h=np.array(hops); print(f"{p.split('/')[-1]:22} {name:6} edges/page {per}: pages of the second step mean {h.mean():.1f} p50 {np.median(h):.0f} p95 {np.percentile(h,95):.0f}  vertices asked same")
