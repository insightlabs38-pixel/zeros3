import pathlib,sys,gzip,hashlib,json,struct,numpy as np,scipy.sparse as sp,time,fractions
from sklearn.feature_extraction.text import TfidfTransformer
root=pathlib.Path(sys.argv[1]);dest=pathlib.Path(sys.argv[2]);dest.mkdir(exist_ok=True);prior={(r["corpus"],r["mode"]):r for r in json.load(open("studies/3357/out/result.json"))["results"]};spec=json.load(open('studies/3350/out/source.json'));results=[]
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
  o0=prior[(o['corpus'],mode)];assert hashlib.sha256(x.indptr.tobytes()+x.indices.tobytes()+x.data.tobytes()).hexdigest()==o0['source_raw_sha'];assert hashlib.sha256(q.indptr.tobytes()+q.indices.tobytes()+q.data.tobytes()).hexdigest()==o0['query_raw_sha'];w=8 if dtype=='f8' else 4
  files=[]
  for name,m in [('source',x),('query',q)]:
   wire=bytearray(struct.pack('<III',m.shape[0],m.shape[1],w))
   for i in range(m.shape[0]):
    l,h=m.indptr[i:i+2];wire+=struct.pack('<I',h-l)
    for c,v in zip(m.indices[l:h],m.data[l:h]):wire+=struct.pack('<I',int(c))+struct.pack('<d' if w==8 else '<f',float(v))
   p=dest/(o['corpus']+'-'+mode+'-'+name+'.bin');p.write_bytes(wire);files.append(dict(name=name,file=p.name,bytes=len(wire),sha=hashlib.sha256(wire).hexdigest()))
  results.append(dict(corpus=o['corpus'],mode=mode,files=files))
print(json.dumps(results,indent=2))
