import pathlib,json,numpy as np
from scipy.stats import wasserstein_distance
base=pathlib.Path(__file__).resolve().parents[1];out=base/'5310/out'
ns={'__file__':str(base/'5308/drift.py')}
exec(compile((base/'5308/drift.py').read_text().split('rows=[];manifest=[]',1)[0],str(base/'5308/drift.py'),'exec'),ns)
def summary(x,proj,bins):
 lo=np.full(proj.shape[1],np.inf);hi=-lo.copy()
 for i in range(0,len(x),64):
  v=x[i:i+64].astype(np.float64)@proj;lo=np.minimum(lo,v.min(axis=0));hi=np.maximum(hi,v.max(axis=0))
 h=np.zeros((bins,len(lo)),np.int64);err=np.zeros(len(lo),np.float64)
 width=np.where(hi>lo,(hi-lo)/bins,1.0);mid=lo[None,:]+(np.arange(bins)[:,None]+.5)*width[None,:]
 mid[:,hi==lo]=lo[hi==lo]
 for i in range(0,len(x),64):
  v=x[i:i+64].astype(np.float64)@proj
  ids=np.minimum(bins-1,np.maximum(0,np.floor((v-lo)/width).astype(np.int64)))
  for j in range(len(lo)):h[:,j]+=np.bincount(ids[:,j],minlength=bins)
  err+=np.abs(v-mid[ids,np.arange(len(lo))[None,:]]).sum(axis=0)
 return mid,h,err/len(x),lo,hi
def sw(a,b,aw=None,bw=None):
 return float(np.mean([wasserstein_distance(a[:,j],b[:,j],u_weights=None if aw is None else aw[:,j],v_weights=None if bw is None else bw[:,j]) for j in range(a.shape[1])]))
rows=[];recs={}
for name,f in [('fashion',ns['fashion']),('weather',ns['weather'])]:
 data=f();proj=np.load(base/'5308/out'/(name+'-codebooks.npz'))['projections'];exact={k:x.astype(np.float64)@proj for k,x in data.items()}
 for bins in (32,64,128,256):
  s={k:summary(x,proj,bins) for k,x in data.items()}
  a,aw,ae,lo,hi=s['base'];recs[f'{name}_{bins}_base_mid']=a;recs[f'{name}_{bins}_base_weights']=aw;recs[f'{name}_{bins}_base_error']=ae
  for label in ('stable','mild','shift'):
   b,bw,be,_,_=s[label];ex=sw(exact['base'],exact[label]);est=sw(a,b,aw,bw);bound=float(ae.mean()+be.mean());assert abs(ex-est)<=bound+1e-12
   rows.append({'family':name,'bins':bins,'group':label,'true_finite_sw1':ex,'estimated_sw1':est,'bound':bound,'interval':[max(0,est-bound),est+bound],'compact_bytes':int(aw.nbytes+ae.nbytes+lo.nbytes+hi.nbytes)})
   recs[f'{name}_{bins}_{label}_mid']=b;recs[f'{name}_{bins}_{label}_weights']=bw;recs[f'{name}_{bins}_{label}_error']=be
  print(name,bins,[(r['group'],round(r['estimated_sw1'],5),round(r['bound'],5))for r in rows if r['family']==name and r['bins']==bins],flush=True)
np.savez_compressed(out/'hist-receipts.npz',**recs)
(out/'hist.json').write_text(json.dumps(rows,indent=2)+'\n')
