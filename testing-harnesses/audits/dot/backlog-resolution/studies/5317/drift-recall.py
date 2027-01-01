import pathlib,tarfile,struct,json,numpy as np
from scipy.stats import wasserstein_distance,spearmanr
base=pathlib.Path(__file__).resolve().parents[1];out=base/'5317/out'
with tarfile.open('/tmp/zs-siftsmall5313.tgz','r:gz') as z:
 def vec(n):
  b=z.extractfile(n).read();d=struct.unpack('<i',b[:4])[0];a=np.frombuffer(b,dtype='<i4').reshape(-1,d+1);assert np.all(a[:,0]==d);return a[:,1:].copy().view('<f4')
 Xs=vec('siftsmall_base.fvecs');Qs=vec('siftsmall_query.fvecs');Ls=vec('siftsmall_learn.fvecs')
ns={'__file__':str(base/'5308/drift.py')};exec(compile((base/'5308/drift.py').read_text().split('rows=[];manifest=[]',1)[0],str(base/'5308/drift.py'),'exec'),ns)
F=ns['fashion']()
def centers(train,k):
 rng=np.random.default_rng(5317);c=train[rng.choice(len(train),k,replace=False)].copy()
 for _ in range(15):
  ids=ns['assign'](train,c);cnt=np.bincount(ids,minlength=k);s=np.zeros_like(c,dtype=np.float64);np.add.at(s,ids,train)
  for j in range(k):
   if cnt[j]:c[j]=s[j]/cnt[j]
 return c
def profile(name,X,L,groups):
 X=X.astype(np.float32);L=L.astype(np.float32);d=X.shape[1];k=64;c=centers(L,k);ids=ns['assign'](X,c)
 buckets=[np.flatnonzero(ids==j) for j in range(k)]
 bc=np.bincount(ids,minlength=k)/len(X)
 baseRes=np.sort(np.linalg.norm(X.astype(np.float64)-c[ids],axis=1))
 rng=np.random.default_rng(5317);proj=rng.normal(size=(d,32));proj/=np.linalg.norm(proj,axis=0);xp=X.astype(np.float64)@proj
 reports=[];queries=[]
 for label,Q in groups.items():
  Q=Q.astype(np.float32);qp=Q.astype(np.float64)@proj
  sw=float(np.mean([wasserstein_distance(xp[:,j],qp[:,j]) for j in range(proj.shape[1])]))
  qcent=np.sum((Q[:,None,:]-c[None,:,:])**2,dtype=np.float64,axis=2)
  qids=qcent.argmin(axis=1);qc=np.bincount(qids,minlength=k)/len(Q);tv=float(.5*np.abs(qc-bc).sum())
  for i,q in enumerate(Q):
   exact=np.sum((X.astype(np.float64)-q)**2,axis=1);truth=np.argsort(exact,kind='stable')[:10]
   res=float(np.sqrt(qcent[i,qids[i]]));percent=float(np.searchsorted(baseRes,res,side='right')/len(baseRes))
   order=np.argsort(qcent[i],kind='stable')
   for probes in (2,4,8,16):
    cand=np.concatenate([buckets[j] for j in order[:probes]])
    top=cand[np.argsort(exact[cand],kind='stable')[:10]]
    recall=len(set(truth)&set(top))/10
    queries.append({'family':name,'group':label,'query':i,'probes':probes,'residual_percentile':percent,'nearest_distance':float(exact[truth[0]]),'recall':recall,'candidates':len(cand)})
  for p in (2,4,8,16):
   r=[x for x in queries if x['family']==name and x['group']==label and x['probes']==p]
   corr=spearmanr([x['residual_percentile'] for x in r],[x['recall'] for x in r]).statistic
   reports.append({'family':name,'group':label,'probes':p,'sw1':sw,'occupancy_tv':tv,'mean_recall':float(np.mean([x['recall'] for x in r])),'mean_candidates':float(np.mean([x['candidates'] for x in r])),'mean_residual_percentile':float(np.mean([x['residual_percentile'] for x in r])),'spearman_residual_recall':None if np.isnan(corr) else float(corr)})
 for r in reports:print(r,flush=True)
 return reports,queries
reports=[];q=[]
prev=out/'initial-drift-recall.json'
if prev.exists():
 saved=json.loads(prev.read_bytes());reports+=[r for r in saved['reports'] if r['family']=='sift'];q+=[r for r in saved['queries'] if r['family']=='sift']
 assert len(reports)==8 and len(q)==800
else:
 a,b=profile('sift',Xs,Ls[:-100],{'official':Qs,'learn_holdout':Ls[-100:]});reports+=a;q+=b
def sample(x):
 return x[np.linspace(0,len(x)-1,100,dtype=int)]
mild_idx=np.linspace(0,len(F['mild'])-1,100,dtype=int)
learn=np.delete(F['mild'],mild_idx,axis=0)
a,b=profile('fashion',F['base'],learn,{'stable':sample(F['stable']),'mild':F['mild'][mild_idx],'shift':sample(F['shift'])});reports+=a;q+=b
(out/'drift-recall.json').write_text(json.dumps({'reports':reports,'queries':q},indent=2)+'\n')
