import pathlib,sys,hashlib,gzip,struct,json,time,numpy as np,zstandard as zz
source=pathlib.Path(sys.argv[1]).read_bytes();assert hashlib.sha256(source).hexdigest()=='346e55b948d973a97e58d2351dde16a484bd415d4595297633bb08f03db6a073';r=gzip.decompress(source);assert struct.unpack('>IIII',r[:16])==(2051,10000,28,28);allx=np.frombuffer(r,dtype='u1',offset=16).reshape(10000,784);data=allx[:4096].copy();queries=allx[4096:4128].copy()
z=zz.ZstdCompressor(level=3,threads=0,write_checksum=True);d=zz.ZstdDecompressor();digest=lambda b:hashlib.sha256(b).digest();HDR=struct.Struct('<8s4I32s32s');ROW=struct.Struct('<4Q32s32s')
def pack(c):return (c[:,::2]|(c[:,1::2]<<4)).tobytes()
def unpack(raw,rows,dim):
 c=np.frombuffer(raw,dtype='u1').reshape(rows,dim//2);out=np.empty((rows,dim),dtype='u1');out[:,::2]=c&15;out[:,1::2]=c>>4;return out
def build(data,block):
 n,dim=data.shape;assert n%block==0 and dim%2==0
 rawsha=digest(data.tobytes());ng=n//block;payload=bytearray();desc=bytearray();offset=HDR.size+ng*ROW.size
 for i in range(0,n,block):
  v=data[i:i+block];h=pack(v>>4);lo=pack(v&15);hf=z.compress(h);lf=z.compress(lo);desc+=ROW.pack(offset+len(payload),len(hf),offset+len(payload)+len(hf),len(lf),digest(h),digest(v.tobytes()));payload+=hf;payload+=lf
 return HDR.pack(b'ZVEC4v01',n,dim,block,ng,rawsha,digest(desc))+desc+payload
class Reader:
 def __init__(self,b,expected_source):
  self.b=b;self.read=0;magic,self.n,self.dim,self.block,ng,rawsha,ds=HDR.unpack(self.get(0,HDR.size));assert magic==b'ZVEC4v01' and self.n==self.block*ng and self.dim%2==0 and self.block>0 and rawsha==expected_source
  desc=self.get(HDR.size,ng*ROW.size);assert digest(desc)==ds;self.rows=list(ROW.iter_unpack(desc));self.headers=self.read;end=self.headers
  for a,h,c,l,*_ in self.rows:assert a==end and c==a+h and c+l<=len(b) and h>0 and l>0;end=c+l
  assert end==len(b)
 def get(self,off,n):
  assert 0<=off<=len(self.b) and 0<=n<=len(self.b)-off;self.read+=n;return self.b[off:off+n]
 def high(self,g):
  a,h,c,l,hsha,rsha=self.rows[g];raw=d.decompress(self.get(a,h));assert len(raw)==self.block*self.dim//2 and digest(raw)==hsha;return unpack(raw,self.block,self.dim)
 def full(self,g,h=None):
  a,hn,c,l,hsha,rsha=self.rows[g];h=self.high(g) if h is None else h;raw=d.decompress(self.get(c,l));assert len(raw)==self.block*self.dim//2;v=(h<<4)|unpack(raw,self.block,self.dim);assert digest(v.tobytes())==rsha;return v
 def verify(self):
  x=hashlib.sha256()
  for i in range(len(self.rows)):x.update(self.full(i).tobytes())
  return x.digest()
def search(wire,source_sha,queries):
 rd=Reader(wire,source_sha);nq=len(queries);tick=time.process_time();codes=np.concatenate([rd.high(g)for g in range(len(rd.rows))]);q32=queries.astype('i4');lo=codes.astype('i4')<<4;hi=lo+15;lows=[];ups=[]
 for q in q32:
  l=np.maximum(np.maximum(lo-q,q-hi),0);u=np.maximum(np.abs(q-lo),np.abs(q-hi));lows.append(np.sum(l*l,axis=1,dtype='i8'));ups.append(np.sum(u*u,axis=1,dtype='i8'))
 lows=np.asarray(lows);ups=np.asarray(ups);mins=lows.reshape(nq,-1,rd.block).min(axis=2);theta=np.partition(ups,9,axis=1)[:,9].copy();hits=[[]for _ in range(nq)];todo=set(range(len(rd.rows)));groups=0;evals=0;indexread=rd.read;boundcpu=time.process_time()-tick
 while todo:
  eligible=[g for g in todo if np.any(mins[:,g]<=theta)]
  if not eligible:break
  g=min(eligible,key=lambda g:(int(np.min(mins[:,g]-theta)),g));todo.remove(g);i=g*rd.block;v=rd.full(g,codes[i:i+rd.block]).astype('i4');groups+=1
  for j,q in enumerate(q32):
   ix=np.flatnonzero(lows[j,i:i+rd.block]<=theta[j]);dist=np.sum((v[ix]-q)**2,axis=1,dtype='i8');evals+=len(ix)*rd.dim
   hits[j]=sorted(hits[j]+[(int(x),i+int(k))for x,k in zip(dist,ix)])[:10]
   if len(hits[j])==10:theta[j]=min(theta[j],hits[j][-1][0])
 return hits,dict(index_read=indexread,read=rd.read,groups=groups,evals=evals,bound_cpu=boundcpu,query_cpu=time.process_time()-tick)
expected=[]
for q in queries.astype('i4'):
 ds=np.sum((data.astype('i4')-q)**2,axis=1,dtype='i8');ii=np.lexsort((np.arange(len(data)),ds))[:10];expected.append([(int(ds[i]),int(i))for i in ii])
results=[];sha=digest(data.tobytes())
for block in (16,32,64,128):
 wire=build(data,block);rd=Reader(wire,sha);assert rd.verify()==sha and rd.read==len(wire);baseline=HDR.size+len(rd.rows)*48+sum(len(z.compress(data[i:i+block].tobytes()))for i in range(0,len(data),block));random=[]
 for i in (0,777,2048,4095):
  rr=Reader(wire,sha);v=rr.full(i//block);assert v[i%block].tobytes()==data[i].tobytes();random.append(rr.read)
 qs=[]
 for nq in (1,8,32):
  hits,m=search(wire,sha,queries[:nq]);assert hits==expected[:nq];m['nq']=nq;qs.append(m)
 # Corrupted header map and accessed high/low groups fail, not silently
 # reconstructed; skip scope cannot claim whole-file verification.
 broken=bytearray(wire);broken[HDR.size+3]^=1
 try:Reader(broken,sha)
 except AssertionError:pass
 else:raise AssertionError("directory damage accepted")
 for off in (rd.rows[0][0]+5,rd.rows[0][2]+5):
  broken=bytearray(wire);broken[off]^=1
  try:Reader(broken,sha).full(0)
  except (AssertionError,zz.ZstdError):pass
  else:raise AssertionError('group damage accepted')
 results.append(dict(block=block,stored=len(wire),baseline=baseline,header_directory=rd.headers,random_reads=random,queries=qs,full_sha=sha.hex(),wire_sha=digest(wire).hex()))
print(json.dumps(dict(source_sha=digest(source).hex(),rows=len(data),dimension=data.shape[1],model='segmented high+low actual serialized container, query path no source array',results=results),indent=2))
