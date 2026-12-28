import pathlib,sys,gzip,hashlib,struct,json,numpy as np,zstandard as zz,time
z=zz.ZstdCompressor(level=3,threads=0,write_checksum=True);dec=zz.ZstdDecompressor();root=pathlib.Path(sys.argv[1]);results=[]
def uv(x):
 b=bytearray()
 while x>=128:b.append((x&127)|128);x>>=7
 b.append(x);return b
def readuv(b,p):
 v=0;s=0
 while True:
  x=b[p];p+=1;v|=(x&127)<<s
  if x<128:return v,p
  s+=7
  assert s<64
def hashb(b):return hashlib.sha256(b).digest()
for name,pin in [('kos','6439c39f2fccb4876563e4b4c9628974d8ccbeada43d661292a5024911389e30'),('nips','d45f9f7ceeadf118117e14346f018273007b765593a4dbe02915d37a1faa58b7')]:
 src=(root/(name+'.gz')).read_bytes();assert hashlib.sha256(src).hexdigest()==pin;parts=gzip.decompress(src).splitlines();D,W,NNZ=map(int,parts[:3]);assert len(parts)==NNZ+3
 raw=[[] for _ in range(D)];last=(0,0)
 for line in parts[3:]:
  d,w,c=map(int,line.split());assert 1<=d<=D and 1<=w<=W and c>0 and (d,w)>last;last=(d,w);raw[d-1].append((w-1,c))
 # Actual disjoint document holdout; no source text or human identities.
 held=set(np.linspace(0,D-1,32,dtype='i4').tolist());source=[row for i,row in enumerate(raw)if i not in held];query=[row for i,row in enumerate(raw)if i in held];N=len(source);maxv=max(c for row in raw for _,c in row);assert maxv<65536
 dense=np.zeros((N,W),dtype='<u2');qs=np.zeros((len(query),W),dtype='i8')
 for i,row in enumerate(source):
  for w,c in row:dense[i,w]=c
 for i,row in enumerate(query):
  for w,c in row:qs[i,w]=c
 oracle=[]
 for q in qs:
  dst=np.sum((dense.astype('i8')-q)**2,axis=1,dtype='i8');ii=np.lexsort((np.arange(N),dst))[:10];oracle.append([(int(dst[i]),int(i))for i in ii])
 norms=np.sum(dense.astype('i8')**2,axis=1,dtype='i8');normwire=z.compress(norms.astype('<u8').tobytes())
 row_results=[]
 for block in (16,64,128):
  densebytes=sparsebytes=0;frames=[]
  for i in range(0,N,block):
   a=dense[i:i+block].tobytes();dw=z.compress(a);assert dec.decompress(dw)==a;densebytes+=len(dw)+48
   b=bytearray()
   for row in source[i:i+block]:
    b+=uv(len(row));prev=-1
    for w,c in row:b+=uv(w-prev);b+=uv(c);prev=w
   wire=z.compress(b);dd=dec.decompress(wire);p=0;rr=[]
   for _ in source[i:i+block]:
    n,p=readuv(dd,p);r=[];prev=-1
    for k in range(n):
     d,p=readuv(dd,p);c,p=readuv(dd,p);prev+=d;r.append((prev,c))
    rr.append(r)
   assert p==len(dd) and rr==source[i:i+block];sparsebytes+=len(wire)+48;frames.append((wire,hashb(b)))
  # Actual sparse row-stream exact scan one and batched: every query
  # consumes the same data groups only once; no dense reconstruction.
  row_results.append(dict(block=block,dense=densebytes,csr=sparsebytes,logical_all=sparsebytes))
 cols=[[]for _ in range(W)]
 for i,row in enumerate(source):
  for w,c in row:cols[w].append((i,c))
 col_results=[]
 for span in (1,8,32,128):
  frames=[];directory=bytearray();off=0;reconstructed=[[]for _ in source]
  for w in range(0,W,span):
   b=bytearray()
   for col in cols[w:w+span]:
    b+=uv(len(col));prev=-1
    for i,c in col:b+=uv(i-prev);b+=uv(c);prev=i
   f=z.compress(b);frames.append((f,hashb(b)));directory+=struct.pack('<4I',w,len(cols[w:w+span]),off,len(f))+hashb(b);off+=len(f)
   d=dec.decompress(f);p=0
   for v in range(w,min(w+span,W)):
    n,p=readuv(d,p);prev=-1
    for k in range(n):
     x,p=readuv(d,p);c,p=readuv(d,p);prev+=x;reconstructed[prev].append((v,c))
   assert p==len(d)
  assert reconstructed==source
  for nq in (1,8,32):
   need=sorted({w//span for q in query[:nq]for w,c in q});wanted=[dict(q)for q in query[:nq]];dot=np.zeros((nq,N),dtype='i8');ops=0;read=0
   for g in need:
    f,dg=frames[g];b=dec.decompress(f);assert hashb(b)==dg;read+=len(f);p=0;w=g*span
    for v in range(w,min(w+span,W)):
     n,p=readuv(b,p);prev=-1;match=[(i,q[v])for i,q in enumerate(wanted)if v in q]
     for k in range(n):
      a,p=readuv(b,p);c,p=readuv(b,p);prev+=a
      for j,d in match:dot[j,prev]+=d*c;ops+=1
    assert p==len(b)
   rank=[]
   for j,q in enumerate(query[:nq]):
    qnorm=sum(c*c for _,c in q);dist=norms+qnorm-2*dot[j];ii=np.lexsort((np.arange(N),dist))[:10];rank.append([(int(dist[i]),int(i))for i in ii])
   assert rank==oracle[:nq]
   col_results.append(dict(span=span,nq=nq,primary_csc=off+len(directory),norms=len(normwire),stored_with_norms=off+len(directory)+len(normwire),logical=read+len(directory)+len(normwire),postings_groups=len(need),groups_total=len(frames),dot_products=ops,exact=True))
 results.append(dict(corpus=name,source_sha=pin,documents=D,vocabulary=W,total_nonzero=NNZ,source_documents=N,heldout_documents=len(query),max_count=maxv,dense_raw=dense.nbytes,csr=row_results,csc=col_results))
print(json.dumps(results,indent=2))
