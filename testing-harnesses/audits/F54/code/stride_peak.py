# Row-repeat rate at the chosen row against the mean rate over all row lengths (coarse sample), per 64 KiB record.
import sys, numpy as np
def peak(p, maxR=512):
    a=np.frombuffer(p,dtype=np.uint8); n=len(a); maxR=min(maxR,n//64)
    idx=np.arange(maxR,n,max(1,(n-maxR)//512))
    rates=np.array([np.mean(a[idx]==a[idx-r]) for r in range(2,maxR+1)])
    best=rates.max(); cand=[r for r in range(2,maxR+1) if rates[r-2]>=best*0.97]; R=cand[0]
    return R, rates[R-2], rates.mean(), np.median(rates)
files=sys.argv[1:]
rng=np.random.default_rng(1)
tests={f:open(f,'rb').read() for f in files}
w=rng.normal(0,0.02,200000).astype(np.float16).tobytes(); tests['synthetic fp16 normal']=w
tests['synthetic f32 walk']=np.cumsum(rng.normal(0,1,100000)).astype(np.float32).tobytes()
for f,b in tests.items():
    for off in (0,len(b)//2):
        p=b[off:off+65536]
        if len(p)<16384: continue
        R,s,m,med=peak(p)
        print(f"{f.split('/')[-1]:30s} R {R:4d} rate {s:.3f} mean {m:.3f} median {med:.3f} peak/mean {s/m:5.2f} peak/median {s/med:5.2f}")
