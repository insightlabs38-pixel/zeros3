"""Authenticated selected-row sidecar for actual stored SciPy NPZ, independent local reference."""
import hashlib,io,json,pathlib,struct,sys,zipfile,ast
import numpy as np,scipy.io as sio,scipy.sparse as sp
def sha(b):return hashlib.sha256(b).hexdigest()
def canonical(x):return json.dumps(x,sort_keys=True,separators=(',',':')).encode()
def npy_header(f):
 first=f.read(8);assert first[:6]==b'\x93NUMPY';major=first[6];n=int.from_bytes(f.read(2 if major==1 else 4),'little');assert major in (1,2,3) and 0<n<=65536
 d=ast.literal_eval(f.read(n).decode('latin1' if major<3 else 'utf8'));dt=np.dtype(d['descr']);assert not dt.hasobject and not d['fortran_order']
 return f.tell(),dt,d['shape']
def member(raw,info):
 h=raw[info.header_offset:info.header_offset+30];assert h[:4]==b'PK\x03\x04' and info.compress_type==zipfile.ZIP_STORED
 n,e=struct.unpack_from('<HH',h,26);start=info.header_offset+30+n+e
 f=io.BytesIO(raw[start:start+info.file_size]);off,dt,shape=npy_header(f)
 assert len(shape)==1 and off+dt.itemsize*shape[0]==info.file_size
 return start+off,dt,shape[0]
def seal(raw,a,page):
 refs={}
 with zipfile.ZipFile(io.BytesIO(raw)) as z:
  assert z.testzip() is None
  for name in ('indices','indptr','data'):
   off,dt,n=member(raw,z.getinfo(name+'.npy'));size=n*dt.itemsize
   hh=[sha(raw[off+i:off+min(size,i+page)]) for i in range(0,size,page)]
   refs[name]=dict(off=off,dtype=dt.str,count=n,length=size,digests=hh)
 return dict(format='NPZ selected CSR ref v1',npzSHA=sha(raw),size=len(raw),shape=list(a.shape),page=page,refs=refs)
class Reader:
 def __init__(self,raw,descriptor,expected,cache):
  assert sha(canonical(descriptor))==expected and len(raw)==descriptor['size']
  self.raw=raw;self.d=descriptor;self.cache={} if cache else None;self.bytes=0;self.pages=0;self.hits=0
 def read(self,name,start,n):
  m=self.d['refs'][name];dt=np.dtype(m['dtype']);assert 0<=start<=start+n<=m['count'];page=self.d['page'];lo=start*dt.itemsize;hi=(start+n)*dt.itemsize;out=bytearray()
  if lo==hi:return np.frombuffer(out,dtype=dt)
  for i in range(lo//page,(hi-1)//page+1):
   key=(name,i);p=self.cache.get(key) if self.cache is not None else None
   a=i*page;b=min(a+page,m['length'])
   if p is None:
    p=self.raw[m['off']+a:m['off']+b];self.bytes+=len(p);self.pages+=1
    if len(p)!=b-a or sha(p)!=m['digests'][i]:raise ValueError('page identity')
    if self.cache is not None:self.cache[key]=p
   else:self.hits+=1
   out+=p[max(lo,a)-a:min(hi,b)-a]
  assert len(out)==(hi-lo)
  return np.frombuffer(out,dtype=dt)
 def row(self,i):
  assert 0<=i<self.d['shape'][0];a,b=map(int,self.read('indptr',i,2));assert 0<=a<=b<=self.d['refs']['data']['count'];ind=self.read('indices',a,b-a);v=self.read('data',a,b-a)
  assert all(0<=x<self.d['shape'][1] for x in ind) and all(x<y for x,y in zip(ind,ind[1:]))
  return ind,v
for p in sorted(list(pathlib.Path(sys.argv[1]).glob('*.source.mtx'))+list(pathlib.Path(sys.argv[2]).glob('*.mtx'))):
 raw=p.read_bytes();field=raw.splitlines()[0].decode().lower().split()[3];m=sio.mmread(io.BytesIO(raw)).tocoo()
 if field=='pattern':m=sp.coo_array((np.ones(m.nnz,dtype=np.bool_),(m.row,m.col)),shape=m.shape)
 a=m.tocsr();f=io.BytesIO();sp.save_npz(f,a,compressed=False);stored=f.getvalue()
 rows=sorted({(i*7919)%a.shape[0] for i in range(32)})
 for page in (4096,16384,65536):
  desc=seal(stored,a,page);expected=sha(canonical(desc));digests=sum(len(x['digests']) for x in desc['refs'].values())
  for cache in (False,True):
   r=Reader(stored,desc,expected,cache);count=0
   for row in rows:
    ind,v=r.row(row);q=a[row:row+1];assert np.array_equal(ind,q.indices) and v.tobytes()==q.data.tobytes();count+=len(ind)
   print(json.dumps(dict(name=p.name,page=page,cache=cache,rows=len(rows),entries=count,source_bytes=len(stored),sidecar_bytes=len(canonical(desc)),digest_bytes=32*digests,read_bytes=r.bytes,pages=r.pages,hits=r.hits,sourceSHA=desc['npzSHA'],sidecarSHA=expected,exact=True),sort_keys=True),flush=True)
  # Owned local corruption control (read selected pointer page from altered source).
  bad=bytearray(stored);off=desc['refs']['indptr']['off'];bad[off]^=1
  try:Reader(bytes(bad),desc,expected,False).row(0)
  except ValueError:pass
  else:raise AssertionError('changed selected page')
