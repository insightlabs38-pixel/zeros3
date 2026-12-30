import pathlib,sys,json,hashlib,collections,time,numpy as np,pyarrow as pa
root=pathlib.Path(sys.argv[1]);ctrl=pathlib.Path(sys.argv[2]);x=json.loads(pathlib.Path('studies/4191/out/fixture-manifest.json').read_text())
def sha(b):return hashlib.sha256(b).hexdigest()
def transform(a,kind):
 if kind=='none':return a.copy()
 if kind=='xor-row':
  b=a.copy();b[...,1:]=a[...,1:]^a[...,:-1];return b
 if kind=='delta-row':
  b=a.copy();b[...,1:]=a[...,1:]-a[...,:-1];return b
 if kind in ('xor-2d','delta-2d'):
  b=a.copy()
  if kind=='xor-2d':
   b[...,1:,:]=a[...,1:,:]^a[...,:-1,:];c=b.copy();c[...,1:]=b[...,1:]^b[...,:-1]
  else:
   b[...,1:,:]=a[...,1:,:]-a[...,:-1,:];c=b.copy();c[...,1:]=b[...,1:]-b[...,:-1]
  return c
 raise ValueError(kind)
def inverse(a,kind):
 if kind=='none':return a
 if kind=='xor-row':return np.bitwise_xor.accumulate(a,axis=-1)
 if kind=='delta-row':return np.add.accumulate(a,axis=-1,dtype=a.dtype)
 if kind=='xor-2d':return np.bitwise_xor.accumulate(np.bitwise_xor.accumulate(a,axis=-1),axis=-2)
 if kind=='delta-2d':return np.add.accumulate(np.add.accumulate(a,axis=-1,dtype=a.dtype),axis=-2,dtype=a.dtype)
def pack(a,layout,w):
 b=a.astype('>u'+str(w)).tobytes();m=np.frombuffer(b,dtype='u1').reshape(-1,w)
 if layout=='raw':return b
 if layout=='byte':return m.T.copy().tobytes()
 if layout=='bit':return np.packbits(np.unpackbits(m,axis=1).T,axis=1).tobytes()
 raise ValueError(layout)
def unpack(b,layout,shape,w):
 n=int(np.prod(shape))
 if layout=='raw':p=b
 elif layout=='byte':p=np.frombuffer(b,dtype='u1').reshape(w,n).T.copy().tobytes()
 else:
  bits=np.unpackbits(np.frombuffer(b,dtype='u1').reshape(w*8,(n+7)//8),axis=1)[:,:n].T
  p=np.packbits(bits,axis=1).tobytes()
 return np.frombuffer(p,dtype='>u'+str(w)).astype('=u'+str(w)).reshape(shape)
modes=[(a,b) for a in ('none','xor-row','delta-row','xor-2d','delta-2d') for b in ('raw','byte','bit')]
seen=set();out=[]
for f in x:
 key=f['original'],f['hdu']
 if key in seen:continue
 seen.add(key);p=(ctrl if f['control'] else root)/f['original'];b=p.read_bytes();assert sha(b)==f['sourceSHA']
 raw=b[f['rawOffset']:f['rawOffset']+f['rawBytes']];assert sha(raw)==f['originalRawSHA'];w=-f['bitpix']//8
 image=np.frombuffer(raw,dtype='>u'+str(w)).astype('=u'+str(w)).reshape(tuple(reversed(f['axes'])))
 if image.ndim==2:image=image[None,...]
 total=collections.Counter();winner=collections.Counter();oracle=0;nt=0;adaptive=0
 for plane in image:
  for y in range(0,plane.shape[0],64):
   for xx in range(0,plane.shape[1],64):
    a=plane[y:y+64,xx:xx+64];scores={};features={}
    for pred,layout in modes:
     b=transform(a,pred);p=pack(b,layout,w);z=pa.compress(p,'zstd')
     d=pa.decompress(z,len(p),'zstd').to_pybytes();v=inverse(unpack(d,layout,a.shape,w),pred)
     assert v.astype('>u'+str(w)).tobytes()==a.astype('>u'+str(w)).tobytes()
     label=pred+'/'+layout;scores[label]=len(z);total[label]+=len(z)
     # Cheap zero-count and repeated-byte proxy on packed transformed bytes.
     # Not trained on other source results; evaluate it as a fixed control.
     ar=np.frombuffer(p,dtype='u1')
     features[label]=int(np.count_nonzero(ar==0))*2+int(np.count_nonzero(ar[1:]==ar[:-1]))
    best=min(scores,key=lambda k:(scores[k],k));winner[best]+=1;oracle+=scores[best]+1
    chosen=max(features,key=lambda k:(features[k],k));adaptive+=scores[chosen]+1;nt+=1
 out.append(dict(file=f['original'],hdu=f['hdu'],control=f['control'],rawBytes=len(raw),tiles=nt,totals=dict(total),winner=dict(winner),oracleWithSelector=oracle,heuristicWithSelector=adaptive))
print(json.dumps(out,indent=2))
