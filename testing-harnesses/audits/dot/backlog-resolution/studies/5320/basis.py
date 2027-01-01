import pathlib,tarfile,struct,numpy as np,time,math,json
base=pathlib.Path(__file__).resolve().parents[1];out=base/'5320/out'
with tarfile.open('/tmp/zs-siftsmall5313.tgz','r:gz') as z:
 def vec(name):
  b=z.extractfile(name).read();d=struct.unpack('<i',b[:4])[0];a=np.frombuffer(b,dtype='<i4').reshape(-1,d+1);assert np.all(a[:,0]==d);return a[:,1:].copy().view('<f4')
 sift=(vec('siftsmall_base.fvecs'),vec('siftsmall_query.fvecs'),vec('siftsmall_learn.fvecs'))
ns={'__file__':str(base/'5308/drift.py')};exec(compile((base/'5308/drift.py').read_text().split('rows=[];manifest=[]',1)[0],str(base/'5308/drift.py'),'exec'),ns)
F=ns['fashion']();fashion=(np.concatenate([F['base'],F['stable']]),F['shift'][:100],F['mild'])
def had(x):
 a=x.copy();n=a.shape[1];k=1
 while k<n:
  v=a.reshape(len(a),-1,k*2);lo=v[:,:,:k].copy();hi=v[:,:,k:].copy();v[:,:,:k]=lo+hi;v[:,:,k:]=lo-hi;k*=2
 return a/math.sqrt(n)
def transform(kind,X,Q,L):
 d=X.shape[1];start=time.perf_counter();mu=L.mean(axis=0);X=X-mu;Q=Q-mu;L=L-mu
 if kind=='axis':
  U=np.argsort(np.var(L,axis=0))[::-1];v=[X[:,U],Q[:,U],L[:,U]];metadata=d*4
 elif kind=='hadamard':
  p=1<<(d-1).bit_length();rng=np.random.default_rng(5320);sign=rng.choice([-1.,1.],size=p)
  def h(x):return had(np.pad(x,((0,0),(0,p-d)))*sign)
  lp=h(L);order=np.argsort(np.var(lp,axis=0))[::-1];v=[h(X)[:,order],h(Q)[:,order],lp[:,order]];metadata=p*5
 elif kind=='block16':
  out=[[],[],[]];vars=[];metadata=0
  for i in range(0,d,16):
   a=L[:,i:i+16];_,P=np.linalg.eigh(a.T@a);P=P[:,::-1];metadata+=P.size*8
   for j,b in enumerate([X,Q,L]):out[j].append(b[:,i:i+16]@P)
   vars.extend(np.var(out[2][-1],axis=0))
  order=np.argsort(vars)[::-1];v=[np.concatenate(a,axis=1)[:,order] for a in out];metadata+=d*4
 else:
  _,P=np.linalg.eigh(L.T@L);P=P[:,::-1];v=[a@P for a in (X,Q,L)];metadata=P.size*8
 return v[0],v[1],metadata,time.perf_counter()-start
def encode(x,bits):
 lo=x.min(axis=0);hi=x.max(axis=0);lev=(1<<bits)-1;step=np.where(hi>lo,(hi-lo)/lev,1)
 z=lo+np.clip(np.rint((x-lo)/step),0,lev)*step;return z,np.max(np.abs(x-z),axis=0)+np.maximum(1,np.max(np.abs(x),axis=0))*2e-12
def lower(x,q,k,bits):
 c,e=encode(x[:,:k],bits);rn=np.linalg.norm(x[:,k:],axis=1);qn=np.linalg.norm(q[:,k:],axis=1);rc,re=encode(rn[:,None],16);rc=rc[:,0];re=float(re[0])
 scale=np.maximum(1,np.max(np.abs(x[:,:k]),axis=0)+np.max(np.abs(q[:,:k]),axis=0))*2e-11
 return np.stack([(np.sum(np.maximum(np.abs(c-z)-e-scale,0)**2,axis=1)+np.maximum(np.abs(rc-r)-re-max(1,np.max(rn),np.max(qn))*2e-11,0)**2)/(1+1e-10) for z,r in zip(q[:,:k],qn)])
rows=[]
for family,data in [('sift',sift),('fashion',fashion)]:
 X,Q,L=[a.astype(np.float64) for a in data]
 D=np.stack([np.sum((X-q)**2,axis=1) for q in Q]);truth=np.argsort(D,axis=1,kind='stable')[:,:10]
 for kind in ('axis','hadamard','block16','pca'):
  Xp,Qp,metadata,seconds=transform(kind,X,Q,L)
  p=lower(Xp,Qp,16,4);fine=lower(Xp,Qp,64,8);assert np.all(p<=D+1e-7)and np.all(fine<=D+1e-7)
  cs=[];rs=[]
  for i in range(len(Q)):
   seed=np.argsort(p[i],kind='stable')[:64];t=np.partition(D[i,seed],9)[9];cand=np.flatnonzero(p[i]<=t);ref= cand[fine[i,cand]<=t];final=ref[np.argsort(D[i,ref],kind='stable')[:10]];assert np.array_equal(final,truth[i]);cs.append(len(cand));rs.append(len(ref))
  result={'family':family,'basis':kind,'rows':len(X),'queries':len(Q),'metadata_bytes':metadata,'prep_seconds':seconds,'mean_refine':float(np.mean(cs)),'mean_exact':float(np.mean(rs)),'payload':len(X)*10+float(np.mean(cs))*66+float(np.mean(rs))*4*X.shape[1]}
  rows.append(result);print(result,flush=True)
(out/'basis.json').write_text(json.dumps(rows,indent=2)+'\n')
