import pathlib,json,numpy as np
base=pathlib.Path(__file__).resolve().parents[1];p=base/'5326/placement.py';ns={'__file__':str(p)}
exec(compile(p.read_text().split('results=[]; data=[]',1)[0],str(p),'exec'),ns)
out=[]
for family,(X,Q,L) in [('sift',ns['sift']),('fashion',ns['fashion'])]:
 if family=='fashion':
  # Original Fashion-MNIST source is uint8; normalized float32 values uniquely invert via nearest integer.
  X=np.rint(X*255).astype(np.int64);Q=np.rint(Q*255).astype(np.int64);L=np.rint(L*255).astype(np.int64)
 else:X=X.astype(np.int64);Q=Q.astype(np.int64);L=L.astype(np.int64)
 d=X.shape[1];orders={'native':np.arange(d),'trained-variance':np.argsort(-np.var(L,axis=0,dtype=np.float64),kind='stable')}
 for ordername,order in orders.items():
  stats={(k,w):[0,0,0] for k in (10,100,1000,0) for w in (8,16,32,64,128)}
  for q in Q:
   terms=(X-q)**2;D=np.sum(terms,axis=1);r=np.sort(D);cum=np.cumsum(terms[:,order],axis=1)
   assert np.array_equal(cum[:,-1],D)
   for k in (10,100,1000,0):
    lim=r[k-1] if k else np.iinfo(np.int64).max
    for w in (8,16,32,64,128):
     # Native float/byte check occurs only between full chunks with >=8 elements remaining. For dimension divisible by8,
     # using only internal full boundaries counts no pointless final check. Integer path may check final full chunk too; note separately.
     stops=np.arange(w,d,w);cut=np.zeros(len(X),dtype=bool);used=np.full(len(X),d,dtype=np.int64);checks=np.full(len(X),len(stops),dtype=np.int64)
     if len(stops):
      exceed=cum[:,stops-1]>lim;cut=exceed.any(axis=1);first=exceed.argmax(axis=1);used[cut]=stops[first[cut]];checks[cut]=first[cut]+1
     assert np.all(D[cut]>lim);assert np.all(used[D<=lim]==d)
     a=stats[k,w];a[0]+=int(used.sum());a[1]+=int(checks.sum());a[2]+=int(cut.sum())
  for (k,w),(n,c,cut) in stats.items():
   N=len(X)*len(Q)
   r={'family':family,'order':ordername,'k':k,'window':w,'rows':N,'full_elements':N*d,'processed_elements':n,'check_count':c,'early_cuts':cut,'mean_elements':n/N,'mean_checks':c/N}
   out.append(r)
   if k in (10,0) and ordername=='native':print(family,k,w,round(n/N,2),round(c/N,2),round(cut/N,3),flush=True)
(base/'5337/out/look.json').write_text(json.dumps(out,indent=2)+'\n')
