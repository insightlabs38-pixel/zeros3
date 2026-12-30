import pathlib,sys,json,hashlib,struct,collections
import numpy as np,pyarrow as pa
roots=list(map(pathlib.Path,sys.argv[1:3]));fs=json.loads(pathlib.Path('studies/4223/out/result.json').read_text())
def sha(b):return hashlib.sha256(b).hexdigest()
def z(b):return len(pa.compress(b,'zstd')) if b else 0
def u(n):
 out=[]
 while n>=128:out.append(n&127|128);n>>=7
 out.append(n);return bytes(out)
def permutations(ids):
 if not len(ids):return b''
 b=bytearray();last=0
 for i in ids:
  i=int(i);d=i-last;last=i;b+=u((d<<1) if d>=0 else ((-d<<1)-1))
 return bytes(b)
def invord(b,n):
 q=[];at=0;last=0
 for _ in range(n):
  d=0
  for j in range(10):
   x=b[at];at+=1;d|=(x&127)<<(7*j)
   if x<128:break
  last+=(-(d>>1)-1 if d&1 else d>>1);q.append(last)
 assert at==len(b);return np.array(q,dtype=np.int64)
def morton(x,bits):
 mn=x.min(axis=0).astype(np.int64);mx=x.max(axis=0).astype(np.int64);rng=mx-mn
 coord=((x.astype(np.int64)-mn)*((1<<bits)-1))//np.maximum(rng,1);codes=np.zeros(len(x),dtype=np.int64)
 for i in range(bits):
  for j in range(3):codes|=((coord[:,j]>>i)&1)<<(3*i+j)
 return np.argsort(codes,kind='stable')
out=[]
for f in fs:
 root=roots[int(f['derived'])];raw=(root/f['file']).read_bytes();assert sha(raw)==f['sourceSHA']
 n,w=f['rows'],f['width'];off=struct.unpack_from('<I',raw,96)[0]
 rows=np.ndarray((n,w),dtype='u1',buffer=raw,offset=off) if n else np.zeros((0,w),dtype='u1')
 xyz=np.ndarray((n,3),dtype='<i4',buffer=raw,offset=off,strides=(w,4)) if n else np.zeros((0,3),dtype='<i4')
 modes=[]
 for width in (128,1024,4096):
  for mode in ('contiguous','morton5','morton10'):
   ids=np.arange(n,dtype=np.int64) if mode=='contiguous' or n==0 else morton(xyz,int(mode[6:]))
   restored=np.empty_like(rows);groups=[];bodyBytes=0;permBytes=0
   storedCodecBytes=0
   for j in range(0,n,width):
    a=ids[j:j+width];b=rows[a].tobytes();coords=xyz[a];lo=coords.min(axis=0);hi=coords.max(axis=0)
    ordinal=permutations(a) if mode!='contiguous' else b''
    if mode!='contiguous':
     recovered=invord(ordinal,len(a));assert np.array_equal(recovered,a);restored[recovered]=np.frombuffer(b,dtype='u1').reshape(len(a),w)
    else:restored[a]=np.frombuffer(b,dtype='u1').reshape(len(a),w)
    wire=pa.compress(b+ordinal,'zstd').to_pybytes();assert pa.decompress(wire,len(b)+len(ordinal),'zstd').to_pybytes()==b+ordinal
    bodyBytes+=len(b);permBytes+=len(ordinal);storedCodecBytes+=len(wire);groups.append((a,lo,hi,len(wire),len(ordinal)))
   assert np.array_equal(rows,restored)
   result=[]
   for q in f['queries']:
    lo=np.array(q['min']);hi=np.array(q['max']);selected=[];cb=0;rawb=0;permb=0;gcount=0
    for a,mi,ma,c,p in groups:
     if np.all((mi<=hi)&(ma>=lo)):
      cb+=c;rawb+=len(a)*w;permb+=p;gcount+=1
      v=xyz[a];selected.extend(a[np.all((v>=lo)&(v<=hi),axis=1)])
    selected.sort();digest=hashlib.sha256()
    for i in selected:
     k=int(i);digest.update(struct.pack('<Q',k));digest.update(rows[k].tobytes())
    assert len(selected)==q['outputRows'] and digest.hexdigest()==q['ordinalRowSHA']
    result.append(dict(mode=q['mode'],selectedGroups=gcount,logicalRawBytes=rawb,ordinalBytes=permb,compressedGroupBytes=cb,output=q['outputBytes']))
   modes.append(dict(mode=mode,width=width,groups=len(groups),rawBytes=bodyBytes,ordinalBytes=permBytes,compressedBytes=storedCodecBytes,chargedBytes=storedCodecBytes+40*len(groups),queries=result))
 out.append(dict(file=f['file'],derived=f['derived'],rows=n,rowBytes=w,wholeRaw=n*w,wholeZstd=z(rows.tobytes()),modes=modes))
print(json.dumps(out,separators=(',',':')))
