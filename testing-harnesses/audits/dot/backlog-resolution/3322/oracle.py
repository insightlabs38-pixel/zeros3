import pathlib,sys,gzip,hashlib,struct,json,numpy as np
p=pathlib.Path(sys.argv[1]);b=p.read_bytes();assert hashlib.sha256(b).hexdigest()=='346e55b948d973a97e58d2351dde16a484bd415d4595297633bb08f03db6a073';r=gzip.decompress(b);assert struct.unpack('>IIII',r[:16])==(2051,10000,28,28);x=np.frombuffer(r,dtype='u1',offset=16).reshape(10000,784);ids=np.array([i for i in range(512)if i%31!=30]);ret=[]
for mode,raw,dtype in [('u8',x,'<i4'),('f32',x.astype('f4')/np.float32(255),'<f4'),('f16',(x.astype('f4')/np.float32(255)).astype('f2'),'<f2')]:
 a=raw[ids].astype('f8');qs=[]
 for j,q in enumerate(raw[512:520]):
  b=q.astype('f8');d=np.sum((a-b)**2,axis=1);order=np.lexsort((ids,d))[:10]
  # Independent scalar order establishes deterministic binary64 accumulation.
  dd=[];qv=b.tolist()
  for i,v in zip(ids,a.tolist()):
   acc=0.0
   for l,r in zip(v,qv):z=l-r;acc+=z*z
   dd.append((acc,int(i)))
  dd.sort();top=dd[:10];assert [i for _,i in top]==[int(ids[i])for i in order];assert np.allclose([d[i]for i in order],[v for v,_ in top],rtol=1e-12,atol=1e-12)
  qs.append(dict(source_image=512+j,query=q.astype(dtype).tobytes().hex(),top=[dict(row=i,distance=v)for v,i in top]))
 ret.append(dict(mode=mode,rows=len(ids),dim=784,queries=qs))
print(json.dumps(ret,separators=(',',':')))
