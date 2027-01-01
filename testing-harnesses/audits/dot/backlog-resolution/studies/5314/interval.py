import pathlib,tarfile,struct,numpy as np,json,math
base=pathlib.Path(__file__).resolve().parents[1];out=base/'5314/out'
with tarfile.open('/tmp/zs-siftsmall5313.tgz','r:gz') as z:
 def vec(name):
  b=z.extractfile(name).read();d=struct.unpack('<i',b[:4])[0];a=np.frombuffer(b,dtype='<i4').reshape(-1,d+1);assert np.all(a[:,0]==d);return a[:,1:].copy().view('<f4')
 sift=(vec('siftsmall_base.fvecs'),vec('siftsmall_query.fvecs'),vec('siftsmall_learn.fvecs'))
ns={'__file__':str(base/'5308/drift.py')};exec(compile((base/'5308/drift.py').read_text().split('rows=[];manifest=[]',1)[0],str(base/'5308/drift.py'),'exec'),ns)
f=ns['fashion']();fashion=(np.concatenate([f['base'][:1000],f['stable'][:1000]]),f['shift'][:100],f['mild'][:1000])
def down(x):return np.nextafter(x,-np.inf)
def up(x):return np.nextafter(x,np.inf)
def dot_intervals(X,U):
 L=np.zeros((len(X),U.shape[1]),np.float64);H=L.copy()
 for i in range(X.shape[1]):
  p=X[:,i,None]*U[i,None,:]
  L=down(L+down(p));H=up(H+up(p))
 return L,H
def gram_bound(U):
 l,h=dot_intervals(U.T,U)
 b=up(np.maximum(np.abs(l),np.abs(h)));rows=np.zeros(len(b))
 for j in range(b.shape[1]):rows=up(rows+b[:,j])
 return float(rows.max())
def full_bounds(X,Q):
 exact=np.stack([np.sum((X-q)**2,axis=1) for q in Q]);upper=[]
 for q in Q:
  z=np.zeros(len(X))
  for i in range(X.shape[1]):
   d=X[:,i]-q[i];lo=down(d);hi=up(d);v=up(np.maximum(np.abs(lo),np.abs(hi))**2);z=up(z+v)
  upper.append(z)
 return exact,np.stack(upper)
def bins(L,H,bits):
 mid=(L+H)*.5
 lo=mid.min(axis=0);hi=mid.max(axis=0);lev=1<<bits;w=np.where(hi>lo,(hi-lo)/lev,1.)
 code=np.minimum(lev-1,np.maximum(0,np.floor((mid-lo)/w).astype(np.int64)))
 # Exactly observed source intervals for each bin, no arbitrary slack.
 blo=np.full((lev,L.shape[1]),np.inf);bhi=-blo.copy()
 for j in range(L.shape[1]):np.minimum.at(blo[:,j],code[:,j],L[:,j]);np.maximum.at(bhi[:,j],code[:,j],H[:,j])
 return blo[code,np.arange(L.shape[1])[None,:]],bhi[code,np.arange(L.shape[1])[None,:]]
def lower(a,b,ql,qh,lam):
 val=np.zeros(len(a))
 for i in range(a.shape[1]):
  d=np.maximum(0,np.maximum(down(a[:,i]-qh[i]),down(ql[i]-b[:,i])))
  val=np.maximum(0,down(val+np.maximum(0,down(d*d))))
 return np.maximum(0,down(val/lam))
rows=[]
for name,(X,Q,L) in [('sift',sift),('fashion',fashion)]:
 X=X.astype(np.float64);Q=Q.astype(np.float64);L=L.astype(np.float64)
 C=L-L.mean(axis=0);_,U=np.linalg.eigh(C.T@C);U=U[:,::-1]
 D,DU=full_bounds(X,Q);truth=np.argsort(D,axis=1,kind='stable')[:,:10]
 for k in (8,16,32,64):
  P=U[:,:k];lam=gram_bound(P);XL,XH=dot_intervals(X,P);QL,QH=dot_intervals(Q,P)
  for bits in (4,8):
   a,b=bins(XL,XH,bits)
   cand=[]
   for j in range(len(Q)):
    dist=lower(a,b,QL[j],QH[j],lam)
    # Lower vs independent raw upper receipts, no pruning beyond an upper
    # bound from ten actually measured original rows.
    assert np.all(dist<=DU[j])
    seed=np.argsort(dist,kind='stable')[:64];threshold=np.partition(DU[j,seed],9)[9]
    ids=np.flatnonzero(dist<=threshold);top=ids[np.argsort(D[j,ids],kind='stable')[:10]]
    assert np.array_equal(top,truth[j]),(name,k,bits,j)
    cand.append(len(ids))
   rows.append({'family':name,'rows':len(X),'queries':len(Q),'dim':X.shape[1],'axes':k,'bits':bits,'operator_upper':lam,'mean_candidates':float(np.mean(cand)),'median':float(np.median(cand)),'payload_bytes_per_row':(k*bits+7)//8,'dictionary_bytes':2*(1<<bits)*k*8})
   print(rows[-1],flush=True)
(out/'interval.json').write_text(json.dumps(rows,indent=2)+'\n')
