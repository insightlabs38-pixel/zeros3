import pathlib,json,numpy as np,heapq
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
 X=np.rint(X[:4096 if fam=='sift' else 3000]*(255 if fam=='fashion' else 1)).astype(np.uint8);L=np.rint(L*(255 if fam=='fashion' else 1)).astype(np.uint8);Q=np.rint(Q*(255 if fam=='fashion' else 1)).astype(np.uint8)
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

  graphs={'full':truth,'fork-only':np.stack(local)}
  ccd=dist(X,np.rint(centers).astype(np.uint8));near=np.argsort(ccd,axis=1,kind='stable')
  for probe in (4,8):
   edges=[]
   for i in range(len(X)):
    candidates=local[i].tolist()
    for j in near[i,:probe]:candidates.extend(buckets[1-int(side[i])][j].tolist())
    a=np.array(candidates);edges.append(a[np.lexsort((a,allD[i,a]))[:k]])
   graphs['cross-'+str(probe)]=np.stack(edges)
  # One fixed representative per trained cell, chosen by distance to center on actual merged source.
  reprs={}
  for j in range(64):
   idx=np.flatnonzero(cells==j)
   if len(idx):reprs[j]=int(idx[np.argmin(ccd[idx,j])])
  qd=dist(Q,X);qcent=dist(Q,np.rint(centers).astype(np.uint8));top=np.argsort(qd,axis=1,kind='stable')[:,:10]
  for kind,edges in graphs.items():
   for budget in (16,32,64,128):
    recall=0.;work=0;expanded=0
    for qi in range(len(Q)):
     seeds=[]
     for j in np.argsort(qcent[qi],kind='stable'):
      if j in reprs:seeds.append(reprs[j])
      if len(seeds)==4:break
     visited=set(seeds);pq=[(int(qd[qi,v]),v) for v in seeds];heapq.heapify(pq);steps=0
     while pq and steps<budget:
      _,v=heapq.heappop(pq);steps+=1
      for w in edges[v]:
       w=int(w)
       if w not in visited:visited.add(w);heapq.heappush(pq,(int(qd[qi,w]),w))
     found=sorted(visited,key=lambda a:(qd[qi,a],a))[:10]
     recall+=len(set(found)&set(top[qi]))/10;work+=len(visited);expanded+=steps
    r={'family':fam,'split':name,'graph':kind,'budget':budget,'mean_recall_at10':recall/len(Q),'mean_distances':work/len(Q),'mean_expansions':expanded/len(Q)}
    reports.append(r);print(r,flush=True)
(base/'5344/out/walk.json').write_text(json.dumps(reports,indent=2)+'\n')
