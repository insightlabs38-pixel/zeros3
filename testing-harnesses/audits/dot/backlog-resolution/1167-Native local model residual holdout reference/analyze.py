"""Family-held-out local descriptive residual analysis; no engine/model edits."""
import sys,re,json,statistics as st
import numpy as np
from scipy.optimize import nnls
from scipy.stats import spearmanr
records={};publication={}
for line in open(sys.argv[1]):
 m=re.search(r'modelresid1167 family=(\S+) publication applied=(\d+) planned=(\d+) current=(\d+)',line)
 if m:publication[m[1]]=list(map(int,m.groups()[1:]));continue
 m=re.search(r'modelresid1167 family=(\S+) phase=(\S+) key=(\d+) whole=(\w+) off=(\d+) n=(\d+) rot=(\d+) modeled_us=([0-9.]+) nodes=(\d+) r0=(\d+) r1=(\d+) infl0=(\d+) infl1=(\d+) raw0=(\d+) raw1=(\d+) depth=(-?\d+) wall_ns=(\d+) cpu_ns=(\d+)',line)
 if not m:continue
 f,p,k,whole,off,n,rot,pr,nodes,r0,r1,i0,i1,raw0,raw1,dep,w,c=m.groups()
 feat=[1,int(nodes),int(r0),int(r1),int(i0),int(i1),int(raw0)+int(raw1),int(n)*(1+max(0,int(dep)))]
 key=(f,p,int(k),whole,int(off),int(n));x=records.setdefault(key,{'feature':feat,'modeled_us':float(pr),'rotations':{}})
 assert x['feature']==feat and x['modeled_us']==float(pr) and rot not in x['rotations']
 x['rotations'][rot]=(int(w)/1e3,int(c)/1e3)
rows=[]
for key,x in sorted(records.items()):
 if len(x['rotations'])!=3:print("incomplete rotations",key,file=sys.stderr);continue
 f,p,k,whole,off,n=key
 rows.append(dict(family=f,phase=p,key=k,whole=whole=='true',offset=off,length=n,features=x['feature'],model=x['modeled_us'],wall=st.median(v[0] for v in x['rotations'].values()),cpu=st.median(v[1] for v in x['rotations'].values())))
print("matched three-rotation rows",len(rows),"publication",publication)
for f in sorted({r['family'] for r in rows}):
 for p in ['ingested','optimized']:
  for whole in [False,True]:
   z=[r for r in rows if r['family']==f and r['phase']==p and r['whole']==whole]
   if not z:continue
   print("geometry",f,p,"whole",whole,len(z),"median predicted/wall/cpu us",[round(st.median(r[k] for r in z),2) for k in ('model','wall','cpu')])
def metrics(y,p):
 p=np.asarray(p);y=np.asarray(y);e=np.abs(p-y)
 r=spearmanr(y,p).statistic if len(set(y))>1 and len(set(p))>1 else float('nan')
 return [round(float(np.median(e)),3),round(float(np.median(e/np.maximum(y,1)))*100,3),round(float(np.max(e/np.maximum(y,1)))*100,3),round(float(r),3)]
fams=sorted({r['family'] for r in rows})
if len(fams)!=3:print("no three-family held-out fit");sys.exit(0)
for target in ('cpu','wall'):
 for held in fams:
  train=[r for r in rows if not r['whole'] and r['family']!=held];test=[r for r in rows if not r['whole'] and r['family']==held]
  if not train or not test:continue
  X=np.array([r['features'] for r in train],dtype=float);V=np.array([r['features'] for r in test],dtype=float)
  y=np.array([r[target] for r in train]);z=np.array([r[target] for r in test]);base=np.array([r['model'] for r in train]);pred=np.array([r['model'] for r in test])
  assert np.all(y>=0) and np.all(z>=0)
  # Normalizing columns for numerical conditioning does not change NNLS prediction.
  denom=np.maximum(np.linalg.norm(X,axis=0),1)
  k=np.linalg.matrix_rank(X/denom)
  coef,_=nnls(X/denom,y,maxiter=1000);coef/=denom
  scale=np.median(y/np.maximum(base,1e-6))
  print("fit",target,"held",held,"train/test/rank",len(train),len(test),k,
        "metric=[median abs us,median abs relative %,max abs relative %,Spearman]",
        "cold",metrics(z,pred),"scaled",metrics(z,pred*scale),"nnls",metrics(z,V@coef),"scale",round(float(scale),5),"coef",[float(v) for v in coef])
