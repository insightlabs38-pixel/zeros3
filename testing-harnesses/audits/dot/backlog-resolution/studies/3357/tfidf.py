import pathlib,sys,gzip,hashlib,json,struct,numpy as np,scipy.sparse as sp,time,fractions
from sklearn.feature_extraction.text import TfidfTransformer
root=pathlib.Path(sys.argv[1]);spec=json.load(open('studies/3350/out/source.json'));results=[]
for o in spec:
 b=(root/(o['corpus']+'.gz')).read_bytes();assert hashlib.sha256(b).hexdigest()==o['archive_sha'];lines=gzip.decompress(b).splitlines();D,W,N=map(int,lines[:3]);held=set(o['heldout']);rr=[];cc=[];vv=[]
 for l in lines[3:]:
  d,w,c=map(int,l.split());rr.append(d-1);cc.append(w-1);vv.append(c)
 a=sp.csr_matrix((np.asarray(vv,dtype='i8'),(rr,cc)),shape=(D,W));src=[i for i in range(D)if i not in held];qry=sorted(held)
 for mode in ('f32','f64','signed-f32'):
  dtype='f8' if mode=='f64' else 'f4';t=TfidfTransformer(norm='l2',use_idf=True,smooth_idf=True,sublinear_tf=False);x=t.fit_transform(a[src].astype(dtype)).tocsr();q=t.transform(a[qry].astype(dtype)).tocsr();x.sort_indices();q.sort_indices();assert x.has_canonical_format and q.has_canonical_format and np.isfinite(x.data).all() and np.isfinite(q.data).all()
  if mode.startswith('signed'):
   # Controlled sign changes of actual library-produced magnitudes.
   for m in (x,q):
    for i in range(m.shape[0]):
     lo,hi=m.indptr[i:i+2];sg=np.where(((m.indices[lo:hi].astype('i8')*1103515245+i*2654435761)>>13)&1,-1,1);m.data[lo:hi]*=sg.astype(dtype)
  def dy(v):
   n,d=float(v).as_integer_ratio();return n,-(d.bit_length()-1)
  uniq=np.unique(np.concatenate([x.data,q.data]));dyads={float(v):dy(v)for v in uniq};exp=min(e for _,e in dyads.values());lut={v:n<<(e-exp)for v,(n,e)in dyads.items()};xs=[];qs=[];posts=[[]for _ in range(W)]
  for m,out in ((x,xs),(q,qs)):
   for i in range(m.shape[0]):
    l,h=m.indptr[i:i+2];out.append([(int(c),lut[float(v)])for c,v in zip(m.indices[l:h],m.data[l:h])])
  for i,row in enumerate(xs):
   for c,v in row:posts[c].append((i,v))
  norms=[sum(v*v for _,v in row)for row in xs];max_norm=max(n.bit_length()for n in norms);max_distance=0;max_dot=0;wide=0;rank_agree=0;signed_dot=0;cancel=0;oracles=[];ops=0;tick=time.process_time()
  for qi,qq in enumerate(qs):
   qn=sum(v*v for _,v in qq);dot={}
   for c,v in qq:
    for i,xv in posts[c]:
     d=xv*v;dot[i]=dot.get(i,0)+d;ops+=1
   max_dot=max(max_dot,max((abs(v).bit_length()for v in dot.values()),default=0));signed_dot+=sum(v<0 for v in dot.values());cancel+=sum(v==0 for v in dot.values())
   dist=[(n+qn-2*dot.get(i,0),i)for i,n in enumerate(norms)];assert min(d for d,_ in dist)>=0;max_distance=max(max_distance,max(d.bit_length()for d,_ in dist));wide+=sum(d.bit_length()>128 for d,_ in dist);top=sorted(dist)[:10]
   qmap=dict(qq)
   for d,i in top:
    xx=dict(xs[i]);direct=sum((xx.get(k,0)-qmap.get(k,0))**2 for k in xx.keys()|qmap.keys());assert direct==d
   # An independent rational reconstruction from actual library floats.
   d,i=top[0];xl,xh=x.indptr[i:i+2];ql,qh=q.indptr[qi:qi+2];xm={int(c):fractions.Fraction(float(v))for c,v in zip(x.indices[xl:xh],x.data[xl:xh])};qm={int(c):fractions.Fraction(float(v))for c,v in zip(q.indices[ql:qh],q.data[ql:qh])};direct=sum((xm.get(k,0)-qm.get(k,0))**2 for k in xm.keys()|qm.keys());assert direct==fractions.Fraction(d)*fractions.Fraction(2)**(2*exp)
   naive=np.asarray(x.multiply(x).sum(axis=1)).ravel().astype('f8')+float(q[qi].multiply(q[qi]).sum())-2*np.asarray((x@q[qi].T).todense()).ravel().astype('f8');ii=np.lexsort((np.arange(len(xs)),naive))[:10];rank_agree+=list(ii)==[i for d,i in top];oracles.append([(str(d),i)for d,i in top])
  results.append(dict(corpus=o['corpus'],mode=mode,rows=len(xs),dimensions=W,queries=len(qs),nonzeros=int(x.nnz),source_raw_sha=hashlib.sha256(x.indptr.tobytes()+x.indices.tobytes()+x.data.tobytes()).hexdigest(),query_raw_sha=hashlib.sha256(q.indptr.tobytes()+q.indices.tobytes()+q.data.tobytes()).hexdigest(),common_binary_exponent=exp,max_norm_bits=max_norm,max_dot_bits=max_dot,max_distance_bits=max_distance,wide_distances=wide,negative_dot_rows=signed_dot,zero_overlap_dot_rows=cancel,naive_rank_agreement=rank_agree,posting_products=ops,cpu=time.process_time()-tick,oracle=oracles))
print(json.dumps(dict(sklearn=__import__('sklearn').__version__,results=results),indent=2))
