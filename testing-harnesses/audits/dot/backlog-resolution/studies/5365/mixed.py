import gzip,tarfile,struct,pathlib,numpy as np,json,hashlib,zlib,os
try:import zstandard as zstd
except ImportError:zstd=None
out=pathlib.Path(__file__).parent/'out'
def sha(x):return hashlib.sha256(x).hexdigest()
with tarfile.open('/tmp/zs-siftsmall5313.tgz') as z:
 b=z.extractfile('siftsmall_base.fvecs').read();d=struct.unpack('<i',b[:4])[0];sift=np.frombuffer(b,'<i4').reshape(-1,d+1)[:,1:].copy().view('<f4')
b=gzip.open('/tmp/zs-mnist5343/t10k-images-idx3-ubyte.gz','rb').read();magic,n,h,w=struct.unpack('>IIII',b[:16]);assert magic==2051;mnist=np.frombuffer(b[16:],np.uint8).reshape(n,h*w).astype('<f4')
datasets=[('sift',sift),('mnist',mnist)]
catalog=json.loads((out.parent.parent/'5311/out/oracle.json').read_text())
for f in catalog['fixtures']:
 if f['label']!='base':continue
 p=pathlib.Path('/tmp/zs-vector-dist5311')/f['name']
 b=p.read_bytes();assert len(b)==f['rows']*f['dim']*4 and sha(b)==f['sha256']
 datasets.append((p.stem,np.frombuffer(b,'<f4').reshape(f['rows'],f['dim'])))
# Rows/dimensions are assessed by exact IEEE identity, not numeric equality.
def exact_bytes(x):return np.ascontiguousarray(x,dtype='<f4').tobytes()
def u8mask(x):
 q=np.clip(np.nan_to_num(x),0,255).astype(np.uint8)
 return q.astype('<f4').view('<u4')==x.view('<u4'),q
def encode(x,mode):
 n,d=x.shape;valid,q=u8mask(x)
 if mode=='stock':
  tag=bool(valid.all());return bytes([int(tag)])+(q.tobytes()if tag else exact_bytes(x))
 if mode=='rows':
  ok=valid.all(axis=1);tags=np.packbits(ok,bitorder='little').tobytes()
  return tags+b''.join(q[i].tobytes()if yes else exact_bytes(x[i])for i,yes in enumerate(ok))
 if mode=='columns':
  ok=valid.all(axis=0);tags=np.packbits(ok,bitorder='little').tobytes()
  return tags+b''.join(q[:,i].tobytes()if yes else exact_bytes(x[:,i])for i,yes in enumerate(ok))
 if mode=='exceptions':
  flat=valid.reshape(-1);pos=np.flatnonzero(~flat)
  # 2-byte ordinal if block elements fit; else 4; no duplicate or reorder.
  fmt='<u2' if n*d<=65536 else '<u4'
  return struct.pack('<I',len(pos))+q.tobytes()+pos.astype(fmt).tobytes()+exact_bytes(x.reshape(-1)[pos])
 raise ValueError(mode)
def decode(b,n,d,mode):
 if mode=='stock':
  if b[0]:return np.frombuffer(b[1:],np.uint8).astype('<f4').reshape(n,d)
  return np.frombuffer(b[1:],'<f4').reshape(n,d)
 if mode in ('rows','columns'):
  a,c=(n,d) if mode=='rows' else (d,n);tags=(a+7)//8
  ok=np.unpackbits(np.frombuffer(b[:tags],np.uint8),bitorder='little')[:a];at=tags;x=np.empty((a,c),'<f4')
  for i,yes in enumerate(ok):
   size=c if yes else c*4
   x[i]=np.frombuffer(b[at:at+size],np.uint8 if yes else '<f4');at+=size
  assert at==len(b)
  return x if mode=='rows' else x.T.copy()
 if mode=='exceptions':
  count=struct.unpack('<I',b[:4])[0];fmt='<u2'if n*d<=65536 else '<u4';w=np.dtype(fmt).itemsize
  x=np.frombuffer(b[4:4+n*d],np.uint8).astype('<f4');at=4+n*d;pos=np.frombuffer(b[at:at+count*w],fmt);at+=count*w
  assert len(b)==at+count*4 and (not len(pos)or (pos[-1]<n*d and np.all(pos[1:]>pos[:-1])))
  x[pos]=np.frombuffer(b[at:],'<f4');return x.reshape(n,d)
rng=np.random.default_rng(5365);res=[];inputs=[]
for name,base in datasets:
 inputs.append({'name':name,'shape':base.shape,'sha':sha(exact_bytes(base))})
 base=base[:4096].copy()
 for fraction in (0,0.01,0.1,0.5,1):
  x=base.copy();ids=rng.choice(len(x),int(len(x)*fraction),False)
  if len(ids):x[ids]=(x[ids]/np.maximum(np.linalg.norm(x[ids],axis=1,keepdims=True),1)).astype('<f4')
  for n in (16,64,128):
   for mode in ('stock','rows','columns','exceptions'):
    raw=zipb=zb=0;blocks=0;exact=hashlib.sha256();code=time_cost=0
    for at in range(0,len(x),n):
     chunk=x[at:at+n];b=encode(chunk,mode);restored=decode(b,len(chunk),chunk.shape[1],mode)
     assert exact_bytes(restored)==exact_bytes(chunk)
     exact.update(exact_bytes(restored));raw+=len(b);zipb+=len(zlib.compress(b,6));zb+=len(zstd.ZstdCompressor(level=3).compress(b))if zstd else 0;blocks+=1
    assert exact.hexdigest()==sha(exact_bytes(x))
    res.append(dict(name=name,fraction=fraction,block_rows=n,mode=mode,raw=raw,zlib=zipb,zstd=zb,blocks=blocks,sha=exact.hexdigest()))
  print(name,fraction,'verified',flush=True)
(out/'mixed.json').write_text(json.dumps({'inputs':inputs,'arms':res},indent=2)+'\n')
