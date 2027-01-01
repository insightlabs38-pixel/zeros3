import pathlib,json,tarfile,struct,numpy as np
base=pathlib.Path(__file__).resolve().parents[1];out=base/'5325/out'
# Definitions only from the independent actual 5324 experiment.
ns={'__file__':str(base/'5324/cells.py')}
exec(compile((base/'5324/cells.py').read_text().split('rows=[]\nfor family,data',1)[0],str(base/'5324/cells.py'),'exec'),ns)
rows=[]
for family,data in [('sift',ns['sift']),('fashion',ns['fashion'])]:
 X,Q,L=data;xd=X.astype(np.float64);qd=Q.astype(np.float64);D=np.stack([np.sum((xd-q)**2,axis=1)for q in qd]);truth=np.argsort(D,axis=1,kind='stable')[:,:10]
 mu=L.mean(axis=0,dtype=np.float64);lc=L.astype(np.float64)-mu;_,P=np.linalg.eigh(lc.T@lc);P=P[:,::-1][:,:64];xp=(xd-mu)@P;qp=(qd-mu)@P
 K=256;c=ns['train'](L,K);ids=ns['ns']['assign'](X,c);members=[np.flatnonzero(ids==j)for j in range(K)];n=np.array([len(a)for a in members])
 # Exact observed radial and projected interval extrema, including outward
 # float32 dictionary representation. One row gets one 4-bit code.
 radial=np.linalg.norm(xd-c[ids].astype(np.float64),axis=1);qr=np.stack([np.linalg.norm(c.astype(np.float64)-q,axis=1)for q in qd])
 lo=np.zeros((K,64));hi=np.zeros((K,64));radius=np.zeros(K)
 for k,idx in enumerate(members):
  if len(idx):
   lo[k]=np.nextafter(xp[idx].min(axis=0).astype(np.float32),-np.inf,dtype=np.float32);hi[k]=np.nextafter(xp[idx].max(axis=0).astype(np.float32),np.inf,dtype=np.float32);radius[k]=radial[idx].max()
 ball=np.maximum(qr-radius[None,:]-1e-7,0)**2
 box=np.stack([np.sum(np.maximum(np.maximum(lo-q,q-hi)-1e-9*np.maximum(1,np.abs(q)),0)**2,axis=1)/(1+1e-10)for q in qp])
 cell=np.maximum(ball,box);threshold=[]
 for qi in range(len(Q)):
  order=np.argsort(qr[qi],kind='stable');seed=[]
  for i in order:
   seed.extend(members[i])
   if len(seed)>=64:break
  threshold.append(np.partition(D[qi,seed],9)[9])
 def bounds(values,bits):
  l=np.zeros(len(values));h=np.zeros(len(values));lev=1<<bits
  for k,idx in enumerate(members):
   if not len(idx):continue
   z=values[idx];mn,mx=z.min(),z.max();w=(mx-mn)/lev if mx>mn else 1.
   code=np.clip(np.floor((z-mn)/w).astype(int),0,lev-1)
   for j in range(lev):
    ix=idx[code==j]
    if len(ix):l[ix]=np.nextafter(values[ix].min().astype(np.float32),-np.inf,dtype=np.float32);h[ix]=np.nextafter(values[ix].max().astype(np.float32),np.inf,dtype=np.float32)
  return l,h
 for label,rb,axes,ab in [('radius4',4,0,0),('axes4x1',0,4,1),('radius2axes2x1',2,2,1),('axes2x2',0,2,2)]:
  rbounds=bounds(radial,rb)if rb else None;pb=[bounds(xp[:,j],ab)for j in range(axes)]
  selected=[];baseSelected=[]
  for qi,t in enumerate(threshold):
   initial=np.flatnonzero((cell[qi,ids]<=t));baseSelected.append(len(initial))
   low=np.zeros(len(X))
   if rb:
    a,b=rbounds;z=qr[qi,ids];low=np.maximum(np.maximum(a-z,z-b)-1e-7,0)**2
   if axes:
    v=np.zeros(len(X))
    for j,(a,b) in enumerate(pb):z=qp[qi,j];v+=np.maximum(np.maximum(a-z,z-b)-1e-9*max(1,abs(z)),0)**2
    low=np.maximum(low,v/(1+1e-10))
   assert np.all(low<=D[qi]+1e-6)
   cand=initial[low[initial]<=t];top=cand[np.argsort(D[qi,cand],kind='stable')[:10]]
   assert np.array_equal(top,truth[qi])
   selected.append(len(cand))
  result={'family':family,'policy':label,'base_rows':len(X),'queries':len(Q),'code_bits':4,'mean_cell_rows':float(np.mean(baseSelected)),'mean_refine_rows':float(np.mean(selected)),'first_level_payload':float(np.mean(baseSelected))/2,'directory_bin_bytes':K*2*4*((1<<rb)if rb else 0)+K*2*4*axes*((1<<ab)if axes else 0)}
  rows.append(result);print(result,flush=True)
(out/'nibbles.json').write_text(json.dumps(rows,indent=2)+'\n')
