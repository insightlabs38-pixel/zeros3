import hashlib,json,pathlib,struct,time,collections
import numpy as np,zstandard as zstd
P=pathlib.Path(__file__).resolve().parents[2];m=json.load(open(P/'studies/5383/out/manifest.json'));data=pathlib.Path('/tmp/zs-frontier5383/pages.bin').read_bytes();assert hashlib.sha256(data).hexdigest()==m['payload_sha']
c=zstd.ZstdCompressor(level=3,write_checksum=True);d=zstd.ZstdDecompressor()
# Exact reversible modular transforms; zero padding only for predictor edges.
def shift(a,l):
 out=np.zeros_like(a)
 if l<len(a):out[l:]=a[:-l]
 return out
def residual(a,l,m=0):
 if l==0:return a.copy()
 if m==0:return a-shift(a,l)
 return a-shift(a,l)-shift(a,m)+shift(a,l+m)
def restore(r,l,m=0):
 if l==0:return r.copy()
 if m==0:
  out=r.copy()
  for k in range(min(l,len(r))):out[k::l]=np.cumsum(r[k::l],dtype=r.dtype)
  return out
 out=np.empty_like(r);mask=(1<<(r.dtype.itemsize*8))-1
 for i,v in enumerate(r):out[i]=(int(v)+(int(out[i-l]) if i>=l else 0)+(int(out[i-m]) if i>=m else 0)-(int(out[i-l-m]) if i>=l+m else 0))&mask
 return out
def zz(a):
 s=a.view(np.dtype('<i'+str(a.dtype.itemsize)));return (a<<1)^((s>>((a.dtype.itemsize*8)-1)).view(a.dtype))
def unzz(a):return (a>>1)^(-(a&1))
def plane(a):return np.ascontiguousarray(a.view('u1').reshape(-1,a.dtype.itemsize).T).tobytes()
def unplane(b,typ,n):return np.frombuffer(np.frombuffer(b,'u1').reshape(typ.itemsize,n).T.copy().tobytes(),typ)
def dict_pack(a):
 vals,inv=np.unique(a,return_inverse=True);w=(len(vals)-1).bit_length()
 # Real serialized fixed-width bit index, not a value-count estimate.
 if w:
  ids=inv.astype(np.uint32);bit=(ids[:,None]>>np.arange(w,dtype=np.uint32))&1;packed=np.packbits(bit.astype(np.uint8).ravel(),bitorder='little').tobytes()
 else:packed=b''
 v=vals.copy()
 if len(v)>1:v[1:]=vals[1:]-vals[:-1]
 payload=c.compress(plane(v))+c.compress(packed)
 head=struct.pack('<IBI',len(vals),w,len(c.compress(plane(v))))
 return head,payload,vals,inv,w
def undict(h,p,typ,n):
 k,w,off=struct.unpack('<IBI',h)
 vals=np.cumsum(unplane(d.decompress(p[:off]),typ,k),dtype=typ)
 b=d.decompress(p[off:])
 if w:
  mat=np.unpackbits(np.frombuffer(b,'u1'),bitorder='little')[:n*w].reshape(n,w)
  ids=(mat.astype(np.uint32)<<np.arange(w,dtype=np.uint32)).sum(axis=1)
 else:ids=np.zeros(n,dtype=np.uint32)
 return vals[ids]
results=[]
for p in m['rows']:
 raw=data[p['offset']:p['offset']+p['size']];assert hashlib.sha256(raw).hexdigest()==p['sha256'];typ=np.dtype('<u'+str(p['width']));a=np.frombuffer(raw,typ)
 modes={};plain=c.compress(raw);assert d.decompress(plain)==raw;modes['raw-zstd']=len(plain)+1
 lags={'weather-air':[(1,0),(53,0),(1325,0),(1,53),(1,1325),(53,1325)],'weather-time':[(1,0),(2,0)],'sift':[(1,0),(128,0),(1,128)],'mnist':[(1,0),(28,0),(784,0),(1,28),(28,784)]}[p['family']]
 for l,k in [(0,0)]+lags:
  r=residual(a,l,k)
  for zig in (False,True) if l else (False,):
   z=zz(r) if zig else r
   for by in (False,True):
    q=plane(z) if by else z.tobytes();b=c.compress(q)
    z0=unplane(d.decompress(b),typ,len(a)) if by else np.frombuffer(d.decompress(b),typ)
    if zig:z0=unzz(z0)
    got=restore(z0,l,k);assert got.tobytes()==raw,(p['family'],l,k,zig,by)
    modes[f'lag{l}-grad{k}-zig{int(zig)}-plane{int(by)}']=len(b)+9
 h,b,*_=dict_pack(a);assert undict(h,b,typ,len(a)).tobytes()==raw
 modes['dict-delta-bitpack']=len(h)+len(b)+1
 if typ.itemsize==4 and p['family'] in ('mnist','sift'):
  fs=a.view('<f4')
  if np.isfinite(fs).all() and (fs>=0).all() and (fs<=255).all():
   u=fs.astype('u1')
   if u.astype('<f4').tobytes()==raw:
    for l,k in [(0,0)]+lags:
     z=residual(u,l,k);b=c.compress(z.tobytes());q=restore(np.frombuffer(d.decompress(b),'u1'),l,k);assert q.astype('<f4').tobytes()==raw
     modes[f'u8-lag{l}-grad{k}']=len(b)+9
 best=min(modes,key=modes.get);results.append(dict(family=p['family'],page=p['page'],sha=p['sha256'],raw=len(raw),openzl=p['openzl'],best=best,modes=modes))
out=dict(source_sha256=m['payload_sha'],zstd=zstd.__version__,results=results)
(P/'studies/5404/out/reference.json').write_text(json.dumps(out,indent=2)+'\n')
for name in sorted({r['family']for r in results}):
 x=[r for r in results if r['family']==name];print(name,'pages',len(x),'raw',sum(r['raw']for r in x),'zstd',sum(r['modes']['raw-zstd']for r in x),'oracle',sum(r['modes'][r['best']]for r in x),'openzl',sum(r['openzl']for r in x),collections.Counter(r['best']for r in x))
