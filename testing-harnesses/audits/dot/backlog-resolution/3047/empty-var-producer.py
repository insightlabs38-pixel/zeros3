import pathlib,sys,json,hashlib,struct,tiledb,numpy as np
root=pathlib.Path(sys.argv[1]);ctx=tiledb.Ctx(tiledb.Config({'sm.compute_concurrency_level':2,'sm.io_concurrency_level':2}));n=1025;v=np.array([b'' if i<512 or i==1024 or i%4==0 else ('value-%04d'%i).encode() for i in range(n)],dtype=object);names=['raw','zstd','gzip'];filters=[[],[tiledb.ZstdFilter(level=3,ctx=ctx)],[tiledb.GzipFilter(level=3,ctx=ctx)]];attrs=[tiledb.Attr(name=k,dtype='ascii',var=True,filters=tiledb.FilterList(f,ctx=ctx),ctx=ctx) for k,f in zip(names,filters)];dim=tiledb.Dim(name='row',domain=(0,n-1),tile=512,dtype=np.int32,ctx=ctx);sc=tiledb.ArraySchema(domain=tiledb.Domain(dim,ctx=ctx),attrs=attrs,sparse=True,capacity=512,ctx=ctx);tiledb.Array.create(str(root),sc,ctx=ctx)
with tiledb.open(str(root),'w',timestamp=1000,ctx=ctx) as a:a[np.arange(n,dtype='i4')]={k:v for k in names}
with tiledb.open(str(root),'r',timestamp=1000,ctx=ctx) as a:
 data=a[:];assert all(np.array_equal(data[k],v) for k in names)
p=next((root/'__fragments').iterdir());out=[]
for i,name in enumerate(names):
 b=(p/f'a{i}_var.tdb').read_bytes();pos=0;rows=[];j=0
 while pos<len(b):
  start=pos;c=struct.unpack_from('<Q',b,pos)[0];pos+=8;parts=[]
  for k in range(c):
   o,w,m=struct.unpack_from('<III',b,pos);pos+=12;meta=b[pos:pos+m];pos+=m;d=b[pos:pos+w];pos+=w;parts.append(dict(orig=o,wire=w,metadata=meta.hex(),wire_hex=d.hex() if o==0 else None))
  expected=b''.join(v[j*512:(j+1)*512]);rows.append(dict(tile=j,byte_range=[start,pos],decoded_bytes=len(expected),decoded_sha=hashlib.sha256(expected).hexdigest(),parts=parts));j+=1
 out.append(dict(name=name,rows=rows))
print(json.dumps(dict(root=str(root),fragment=p.name,fields=out),indent=2))
