"""modelfit.py FILE...: measured first whole read (CPU ms, one core) against the planner's whole-read price and the DF127 work fit."""
import json,sys,numpy as np
R=[]
for p in sys.argv[1:]:
    for l in open(p):
        r=json.loads(l)
        for k,v in r.get("model",{}).items():
            if k in r["read_ms"]: R.append((k,r["epoch"],r["read_ms"][k],*v))
A=np.array([x[2:] for x in R],float) # ms, model, MB, raw, defl, prog, recs, depth
ms=A[:,0]
def rep(n,p):
    q=p/ms; c=np.corrcoef(np.argsort(np.argsort(p)),np.argsort(np.argsort(ms)))[0,1]
    for d in (0,1,2):
        s=A[:,7]==d
        if s.any(): print("%-10s depth %d n %3d predicted/measured median %.2f p10 %.2f p90 %.2f"%(n,d,s.sum(),np.median(q[s]),*np.quantile(q[s],[.1,.9])))
    print("%-10s rank corr %.3f  rms log %.3f"%(n,c,np.sqrt(np.mean((np.log(q)-np.median(np.log(q)))**2))))
rep("current",A[:,1])
rep("df127",A[:,2]*1.0+A[:,3]*1.5+A[:,4]*3.9+A[:,5]*66)
from itertools import product
X=np.c_[A[:,2:6],A[:,6],np.ones(len(A))]; w=np.array([1,1.5,3.9,66,.05,.2]); err=lambda w:(np.log(X@w/ms)**2).sum()
st=2.0
while st>1.01:
    o=err(w)
    for i in range(6):
        for f in(st,1/st):
            v=w.copy(); v[i]*=f
            if err(v)<err(w): w=v
    if err(w)>o*.9999: st**=.5
print("fit ms: /MB out %.2f raw %.2f defl %.2f prog %.1f /record %.3f const %.2f"%tuple(w)); rep("fit",X@w)
# physically constrained: MB returned costs 1.0 (copy and object digest, DF127); tested on DF127's own reads (raw/readcost.txt)
import re,os
lock={0:1.0,5:.16}; w=np.array([1,1.5,3.9,66,.1,.16]); st=2.0
while st>1.01:
    o=err(w)
    for i in range(6):
        if i in lock: continue
        for f in(st,1/st):
            v=w.copy(); v[i]*=f
            if err(v)<err(w): w=v
    if err(w)>o*.9999: st**=.5
print("constrained: /MB out %.2f raw %.2f defl %.2f prog %.1f /record %.3f const %.2f"%tuple(w)); rep("constr",X@w)
T=[]
for l in open(os.path.dirname(os.path.abspath(__file__))+"/../../DF127/raw/readcost.txt"):
    v=dict(re.findall(r"(\w[\w/]*)=([\d.]+)",l))
    if "pMB" in v and "-st/" not in l:
        f=lambda k:float(v[k]); size=f("MB"); d=1 if f("progs")>8 else 0
        T.append((f("ms"),size,f("pMB")*f("raw"),f("pMB")*f("defl"),f("progKB")/1024,f("pieces")+f("progs"),d))
T=np.array(T); q=np.c_[T[:,1:6],np.ones(len(T))]@w/T[:,0]
print("DF127 reads n %d: constrained median %.2f p10 %.2f p90 %.2f rms log %.3f"%(len(T),np.median(q),*np.quantile(q,[.1,.9]),np.sqrt(np.mean((np.log(q)-np.median(np.log(q)))**2))))
old=(.164+T[:,5]*.34+(T[:,3]+T[:,4])*1.8+T[:,1]*6.4*T[:,6])/T[:,0]
print("DF127 reads n %d: current     median %.2f p10 %.2f p90 %.2f rms log %.3f"%(len(T),np.median(old),*np.quantile(old,[.1,.9]),np.sqrt(np.mean((np.log(old)-np.median(np.log(old)))**2))))
