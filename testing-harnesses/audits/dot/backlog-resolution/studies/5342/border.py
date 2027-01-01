import pathlib,json,numpy as np
base=pathlib.Path(__file__).resolve().parents[1];p=base/'5326/placement.py';ns={'__file__':str(p)}
exec(compile(p.read_text().split('results=[]; data=[]',1)[0],str(p),'exec'),ns)
reports=[]
def dist(A,B):
 A=A.astype(np.float64);B=B.astype(np.float64);return np.rint(np.sum(A*A,axis=1)[:,None]+np.sum(B*B,axis=1)[None,:]-2*A@B.T).astype(np.int64)
def train(L,k):
 rng=np.random.default_rng(5342);c=L[rng.choice(len(L),k,replace=False)].astype(np.float32)
 for _ in range(10):
  ids=ns['ns']['assign'](L.astype(np.float32),c);cnt=np.bincount(ids,minlength=k);sums=np.zeros_like(c,dtype=np.float64);np.add.at(sums,ids,L)
  for j in range(k):
   if cnt[j]:c[j]=sums[j]/cnt[j]
 return c
for fam,(X,Q,L) in [('sift',ns['sift']),('fashion',ns['fashion'])]:
 X=np.rint(X[:4096 if fam=='sift' else 3000]*(255 if fam=='fashion' else 1)).astype(np.uint8);L=np.rint(L*(255 if fam=='fashion' else 1)).astype(np.uint8)
 d=X.shape[1];k=16;centers=train(L,64);cells=ns['ns']['assign'](X.astype(np.float32),centers)
 allD=dist(X,X);np.fill_diagonal(allD,np.iinfo(np.int64).max);truth=np.argsort(allD,axis=1,kind='stable')[:,:k]
 perm=np.random.default_rng(5342).permutation(len(X));root=np.zeros(len(X),np.int8);root[perm[len(X)//2:]]=1
 # Partition by far end of a training-derived dominant variance coordinate, balanced by stable row rank.
 axis=np.argmax(np.var(L,axis=0,dtype=np.float64));space=np.zeros(len(X),np.int8);space[np.argsort(X[:,axis],kind='stable')[len(X)//2:]]=1
 for name,side in [('random',root),('spatial',space)]:
  groups=[np.flatnonzero(side==g) for g in (0,1)];buckets=[[np.flatnonzero((side==g)&(cells==j)) for j in range(64)] for g in (0,1)]
  local=[]
  for i in range(len(X)):
   z=groups[side[i]];local.append(z[np.argsort(allD[i,z],kind='stable')[:k]])
  unchanged=sum(np.array_equal(a,b) for a,b in zip(local,truth))
  cf=2*len(groups[0])*len(groups[1]);axes=np.argsort(-np.var(L,axis=0,dtype=np.float64),kind='stable')
  for width in (16,32,64):
   dims=axes[:width];lo=np.zeros((2,64,width),np.int64);hi=lo.copy()
   for s in (0,1):
    for j,idx in enumerate(buckets[s]):
     if len(idx):lo[s,j]=X[idx][:,dims].min(axis=0);hi[s,j]=X[idx][:,dims].max(axis=0)
   looked=0;visited=0
   for i,x in enumerate(X):
    target=1-int(side[i]);v=x[dims].astype(np.int64);diff=np.maximum(np.maximum(lo[target]-v,v-hi[target]),0);lower=np.sum(diff*diff,axis=1)
    bound=allD[i,local[i][-1]];cand=local[i].tolist()
    for j in np.argsort(lower,kind='stable'):
     if lower[j]>bound:break
     idx=buckets[target][j]
     if not len(idx):continue
     looked+=len(idx);visited+=1;cand.extend(idx.tolist());a=np.array(cand);order=np.lexsort((a,allD[i,a]))[:k];cand=a[order].tolist();bound=allD[i,cand[-1]]
    if not np.array_equal(cand,truth[i]):raise Exception(('exact merge',fam,name,width,i,cand,truth[i].tolist()))
   r={'family':fam,'split':name,'method':'exact-box','axes':width,'rows':len(X),'k':k,'unchanged_local_rows':unchanged,'cross_pairs':cf,'examined':looked,'visited_cells':visited,'fraction':looked/cf,'edge_recall':1.0};reports.append(r);print(r,flush=True)
  ccd=dist(X,np.rint(centers).astype(np.uint8));near=np.argsort(ccd,axis=1,kind='stable')
  for probe in (4,8):
   seen=0;recall=0.0;visited=0
   for i in range(len(X)):
    candidates=local[i].tolist()
    for j in near[i,:probe]:
     a=buckets[1-int(side[i])][j];seen+=len(a);visited+=bool(len(a));candidates.extend(a.tolist())
    a=np.array(candidates);top=a[np.lexsort((a,allD[i,a]))[:k]];recall+=len(set(top)&set(truth[i]))/k
   r={'family':fam,'split':name,'method':'approx-probe','axes':probe,'rows':len(X),'k':k,'unchanged_local_rows':unchanged,'cross_pairs':cf,'examined':seen,'visited_cells':visited,'fraction':seen/cf,'edge_recall':recall/len(X)};reports.append(r);print(r,flush=True)
(base/'5342/out/border.json').write_text(json.dumps(reports,indent=2)+'\n')
