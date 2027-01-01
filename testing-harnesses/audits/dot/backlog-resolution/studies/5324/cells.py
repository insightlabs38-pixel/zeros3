import pathlib,tarfile,struct,json,numpy as np
base=pathlib.Path(__file__).resolve().parents[1];out=base/'5324/out'
with tarfile.open('/tmp/zs-siftsmall5313.tgz','r:gz') as z:
 def vec(name):
  b=z.extractfile(name).read();d=struct.unpack('<i',b[:4])[0];a=np.frombuffer(b,dtype='<i4').reshape(-1,d+1);assert np.all(a[:,0]==d);return a[:,1:].copy().view('<f4')
 sift=(vec('siftsmall_base.fvecs'),vec('siftsmall_query.fvecs'),vec('siftsmall_learn.fvecs'))
ns={'__file__':str(base/'5308/drift.py')};exec(compile((base/'5308/drift.py').read_text().split('rows=[];manifest=[]',1)[0],str(base/'5308/drift.py'),'exec'),ns)
F=ns['fashion']();fashion=(np.concatenate([F['base'],F['stable']]),F['shift'][:100],F['mild'])
def train(L,k):
 rng=np.random.default_rng(5324+k);c=L[rng.choice(len(L),k,replace=False)].copy()
 for _ in range(12):
  ids=ns['assign'](L,c);cnt=np.bincount(ids,minlength=k);s=np.zeros_like(c,dtype=np.float64);np.add.at(s,ids,L)
  for j in range(k):
   if cnt[j]:c[j]=s[j]/cnt[j]
 return c
rows=[]
for family,data in [('sift',sift),('fashion',fashion)]:
 X,Q,L=data;D=np.stack([np.sum((X.astype(np.float64)-q.astype(np.float64))**2,axis=1) for q in Q]);truth=np.argsort(D,axis=1,kind='stable')[:,:10]
 mean=L.mean(axis=0,dtype=np.float64);Lx=L.astype(np.float64)-mean;_,P=np.linalg.eigh(Lx.T@Lx);P=P[:,::-1][:,:64];Xp=(X.astype(np.float64)-mean)@P;Qp=(Q.astype(np.float64)-mean)@P
 for K in (64,256):
  c=train(L,K);ids=ns['assign'](X,c);buckets=[np.flatnonzero(ids==j) for j in range(K)];n=np.array([len(a) for a in buckets]);rad=np.zeros(K);lo=np.zeros((K,64));hi=np.zeros((K,64))
  for i,idx in enumerate(buckets):
   if not len(idx):continue
   rad[i]=np.linalg.norm(X[idx].astype(np.float64)-c[i],axis=1).max()
   lo[i]=np.nextafter(Xp[idx].min(axis=0).astype(np.float32),-np.inf,dtype=np.float32).astype(np.float64)
   hi[i]=np.nextafter(Xp[idx].max(axis=0).astype(np.float32),np.inf,dtype=np.float32).astype(np.float64)
  cen=np.stack([np.linalg.norm(c.astype(np.float64)-q,axis=1) for q in Q]);ball=np.maximum(cen-rad[None,:]-1e-7,0)**2
  seed=[]
  for qi in range(len(Q)):
   order=np.argsort(cen[qi],kind='stable');chosen=[]
   for i in order:
    chosen.extend(buckets[i])
    if len(chosen)>=64:break
   seed.append((np.partition(D[qi,chosen],9)[9],len(chosen)))
  for name,k in [('ball',0),('box',16),('box',32),('box',64),('combined',16),('combined',32),('combined',64)]:
   if k:
    # empirical outward float32 extents + conservative projection slack.
    box=np.stack([np.sum(np.maximum(np.maximum(lo[:,:k]-q[:k],q[:k]-hi[:,:k]) - 1e-9*np.maximum(1,np.abs(q[:k])),0)**2,axis=1)/(1+1e-10) for q in Qp])
   bound=ball if name=='ball' else box if name=='box' else np.maximum(ball,box)
   assert np.all(bound[:,ids]<=D+1e-6)
   chosenCells=[];chosenRows=[];seedRows=[]
   for qi,(threshold,sn) in enumerate(seed):
    keep=np.flatnonzero((bound[qi]<=threshold)&(n>0));candidate=np.concatenate([buckets[i] for i in keep])
    top=candidate[np.argsort(D[qi,candidate],kind='stable')[:10]]
    # stable candidate order might differ on ties; compare exact distance then set.
    assert set(top)==set(truth[qi]) or np.array_equal(np.sort(D[qi,top]),np.sort(D[qi,truth[qi]]))
    chosenCells.append(len(keep));chosenRows.append(len(candidate));seedRows.append(sn)
   meta=K*(X.shape[1]*4+8+(8*k if k else 0))
   result={'family':family,'centres':K,'policy':name,'axes':k,'base_rows':len(X),'queries':len(Q),'cell_directory_bytes':meta,'mean_seed_rows':float(np.mean(seedRows)),'mean_cells':float(np.mean(chosenCells)),'mean_rows':float(np.mean(chosenRows)),'fraction_rows':float(np.mean(chosenRows)/len(X))}
   rows.append(result);print(result,flush=True)
(out/'cells.json').write_text(json.dumps(rows,indent=2)+'\n')
