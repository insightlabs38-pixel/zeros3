import pathlib,hashlib,json,numpy as np
from scipy.stats import wasserstein_distance
base=pathlib.Path(__file__).resolve().parents[1];out=base/'5309/out'
ns={'__file__':str(base/'5308/drift.py')}
exec(compile((base/'5308/drift.py').read_text().split('rows=[];manifest=[]',1)[0],str(base/'5308/drift.py'),'exec'),ns)
fn={'fashion':ns['fashion'],'weather':ns['weather']}
def summary(x,buckets):
 z=np.sort(x,axis=0);n,dim=z.shape
 # Equal count blocks, last block may differ by one. A median minimizes
 # absolute approximation error; keep its measured finite empirical residual.
 borders=np.arange(buckets+1)*n//buckets
 pts=[];w=[];cost=np.zeros(dim,np.float64)
 for i in range(buckets):
  a,b=borders[i:i+2]
  if a==b:continue
  r=z[a+(b-a)//2].copy();pts.append(r);w.append(b-a);cost+=np.abs(z[a:b]-r).sum(axis=0)
 return np.stack(pts),np.asarray(w,np.int64),cost/n
def sw(a,b,aw=None,bw=None):
 return float(np.mean([wasserstein_distance(a[:,j],b[:,j],u_weights=aw,v_weights=bw) for j in range(a.shape[1])]))
rows=[];receipts={}
for name,f in fn.items():
 data=f();proj=np.load(base/'5308/out'/(name+'-codebooks.npz'))['projections']
 values={k:x.astype(np.float64)@proj for k,x in data.items()}
 for k in (16,32,64,128):
  summaries={label:summary(x,k) for label,x in values.items()}
  for label,r in summaries.items():
   p,w,e=r;receipts[f'{name}_{k}_{label}_values']=p;receipts[f'{name}_{k}_{label}_weights']=w;receipts[f'{name}_{k}_{label}_error']=e
  a,aw,ae=summaries['base']
  for label in ('stable','mild','shift'):
   b,bw,be=summaries[label];ex=sw(values['base'],values[label]);est=sw(a,b,aw,bw);bound=float(ae.mean()+be.mean())
   assert abs(ex-est)<=bound+1e-12
   rows.append({'family':name,'buckets':k,'group':label,'true_finite_sw1':ex,'estimated_sw1':est,'bound':bound,'interval':[max(0,est-bound),est+bound],'bytes':int(a.nbytes+aw.nbytes+ae.nbytes)})
  print(name,k,[(r['group'],round(r['estimated_sw1'],5),round(r['bound'],5)) for r in rows if r['family']==name and r['buckets']==k],flush=True)
np.savez_compressed(out/'quantile-receipts.npz',**receipts)
(out/'quantile.json').write_text(json.dumps(rows,indent=2)+'\n')
