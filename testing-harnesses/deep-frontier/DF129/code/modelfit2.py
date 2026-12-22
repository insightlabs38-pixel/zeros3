"""modelfit2.py FILE...: whole-read terms with the codec of delta programs apart (lab runs with DF129_READS=1, one run at a time).
Per MB returned 1.0 and per MB of raw pins 1.5 come from DF127; the rest is fitted (least squares of the log ratio)."""
import json,sys,numpy as np
A=[]
for p in sys.argv[1:]:
    for l in open(p):
        r=json.loads(l)
        for k,v in r.get("model",{}).items():
            if k in r["read_ms"] and len(v)>7: A.append((r["read_ms"][k],v[1],v[2],v[3],v[4],v[7],v[5],v[6],v[0]))
A=np.array(A,float); ms=A[:,0]; X=np.c_[A[:,1:7],np.ones(len(A))]
def fit(m,cols):
    w=np.array([1,1.5,3,30,90,.06,.16]); err=lambda w:(np.log(X[m]@w/ms[m])**2).sum(); st=2.0
    while st>1.01:
        o=err(w)
        for i in cols:
            for f in(st,1/st):
                v=w.copy(); v[i]*=f
                if err(v)<err(w): w=v
        if err(w)>o*.9999: st**=.5
    return w
def rep(n,w,m):
    q=X[m]@w/ms[m]; print("%-34s n %3d median %.2f p10 %.2f p90 %.2f rms log %.3f"%(n,m.sum(),np.median(q),*np.quantile(q,[.1,.9]),np.sqrt(np.mean(np.log(q)**2))))
al=np.ones(len(A),bool); w=fit(al,[2,3,4,5])
print("fit ms: MB returned %.2f raw %.2f compressed %.2f DEFLATE program %.1f LZRC program %.1f record %.3f const %.2f"%tuple(w)); rep("fit, all",w,al)
half=np.arange(len(A))%2==0; rep("fitted on half, other half",fit(half,[2,3,4,5]),~half)
print("objects by codec: DEFLATE %d LZRC %d"%((A[:,4]>.02).sum(),(A[:,5]>.02).sum()))
for n,m in(("DEFLATE programs",A[:,4]>.1),("LZRC programs",A[:,5]>.1),("no program",(A[:,4]+A[:,5])<=.02)): rep(n,w,m)
rep("one program price of 90",np.array([1,1.5,3,90,90,.06,.16]),al)
W=np.array([1,1.5,3,30,90,.06,.16]); rep("engine terms (30/90)",W,al)
