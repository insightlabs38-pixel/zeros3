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
 models=[]
 for block in (128,512,1024):
  for span in (8,32,128):
   frames=[];blocks=[];store=0;recon=[[]for _ in source]
   for start in range(0,N,block):
    gs={}
    for i,row in enumerate(source[start:start+block]):
     for w,c in row:gs.setdefault(w//span,{}).setdefault(w,[]).append((i,c))
    first=len(frames)
    for g,terms in sorted(gs.items()):
     b=bytearray();b+=uv(len(terms));prev=-1
     for w,post in sorted(terms.items()):
      b+=uv(w-prev);b+=uv(len(post));prev=w;last=-1
      for p,c in post:b+=uv(p-last);b+=uv(c);last=p
     wire=z.compress(b);frames.append((start,g,wire,hashb(b)));store+=len(wire)+56
     decoded=dec.decompress(wire);at=0;n,at=readuv(decoded,at);prev=-1
     for _ in range(n):
      v,at=readuv(decoded,at);prev+=v;k,at=readuv(decoded,at);last=-1
      for _ in range(k):
       p,at=readuv(decoded,at);c,at=readuv(decoded,at);last+=p;recon[start+last].append((prev,c))
     assert at==len(decoded)
    blocks.append((start,first,len(frames)));store+=24
   assert recon==source
   directory=len(frames)*56+len(blocks)*24
   # Cold random row reads one local column-block; all physical group
   # bytes there, not global postings. Independently reconstruct exact row.
   random_reads=[]
   for row in (0,N//3,N//2,N-1):
    st,first,end=blocks[row//block];items=[];rd=directory
    for _,g,wire,sha in frames[first:end]:
     b=dec.decompress(wire);assert hashb(b)==sha;rd+=len(wire);at=0;n,at=readuv(b,at);prev=-1
     for _ in range(n):
      d,at=readuv(b,at);prev+=d;k,at=readuv(b,at);last=-1
      for _ in range(k):
       p,at=readuv(b,at);c,at=readuv(b,at);last+=p
       if st+last==row:items.append((prev,c))
    assert items==source[row];random_reads.append(rd)
   for nq in (1,8,32):
    wanted=[dict(q)for q in query[:nq]];groups={w//span for q in query[:nq]for w,c in q};dot=np.zeros((nq,N),dtype='i8');rd=directory+len(normwire);ops=0;requested=0
    for start,g,wire,sha in frames:
     if g not in groups:continue
     b=dec.decompress(wire);assert hashb(b)==sha;requested+=1;rd+=len(wire);at=0;n,at=readuv(b,at);prev=-1
     for _ in range(n):
      d,at=readuv(b,at);prev+=d;k,at=readuv(b,at);last=-1;match=[(i,q[prev])for i,q in enumerate(wanted)if prev in q]
      for _ in range(k):
       p,at=readuv(b,at);c,at=readuv(b,at);last+=p
       for j,val in match:dot[j,start+last]+=val*c;ops+=1
     assert at==len(b)
    rank=[]
    for j,q in enumerate(query[:nq]):
     dist=norms+sum(c*c for _,c in q)-2*dot[j];ii=np.lexsort((np.arange(N),dist))[:10];rank.append([(int(dist[i]),int(i))for i in ii])
    assert rank==oracle[:nq]
    models.append(dict(block=block,span=span,nq=nq,stored=store+len(normwire),logical=rd,random_rows=random_reads,frames=len(frames),frames_read=requested,metadata=directory,ops=ops,exact=True))
 results.append(dict(corpus=name,source_sha=pin,source_documents=N,dimensions=W,models=models))
print(json.dumps(results,indent=2))
