import pathlib,sys,struct,hashlib,json,tiledb,numpy as np,zstandard
root=pathlib.Path(sys.argv[1]);ctx=tiledb.Ctx(tiledb.Config({'sm.compute_concurrency_level':2,'sm.io_concurrency_level':2}));n=1026;ix=np.arange(n,dtype=np.int64)
values={'linear16':(ix*7-3000).astype('<i2'),'constant16':np.full(n,-11,dtype='<i2'),'wide16':np.where(ix%2,-29000,29000).astype('<i2'),'wide32':np.where(ix%2,-10000000,10000000).astype('<i4'),'quadratic64':(1000000000000+ix*ix*31-ix*123456).astype('<i8')}
attrs=[tiledb.Attr(name=k,dtype=v.dtype,filters=tiledb.FilterList([tiledb.DoubleDeltaFilter(ctx=ctx),tiledb.ZstdFilter(level=3,ctx=ctx)],ctx=ctx),ctx=ctx) for k,v in values.items()];d=tiledb.Domain(tiledb.Dim(name='row',domain=(0,n-1),tile=512,dtype=np.int32,ctx=ctx),ctx=ctx);sc=tiledb.ArraySchema(domain=d,attrs=attrs,sparse=True,capacity=512,ctx=ctx);tiledb.Array.create(str(root),sc,ctx=ctx)
with tiledb.open(str(root),'w',timestamp=1000,ctx=ctx) as a:a[ix.astype('i4')]=values
with tiledb.open(str(root),'r',timestamp=1000,ctx=ctx) as a:
 r=a[:];assert all(np.array_equal(r[k],v) for k,v in values.items())
p=next((root/'__fragments').iterdir());zd=zstandard.ZstdDecompressor();rows=[]
for i,(key,v) in enumerate(values.items()):
 b=(p/f'a{i}.tdb').read_bytes();pos=0;out=[];j=0
 while pos<len(b):
  start=pos;c,n,w,m=struct.unpack_from('<QIII',b,pos);pos+=20;assert c==1 and m==24;meta=b[pos:pos+m];pos+=m;data=b[pos:pos+w];pos+=w;nm,nd,mo,mw,do,dw=struct.unpack('<6I',meta);assert (nm,nd)==(1,1);prior=zd.decompress(data[:mw],max_output_size=mo);inner=zd.decompress(data[mw:],max_output_size=do);assert struct.unpack('<4I',prior)==(0,1,n,len(inner));raw=v[j*512:(j+1)*512].tobytes();assert len(raw)==n
  out.append(dict(tile=j,byte_range=[start,pos],inner_bytes=len(inner),inner_prefix=inner[:min(32,len(inner))].hex(),raw_sha=hashlib.sha256(raw).hexdigest(),raw_bytes=n,inner_sha=hashlib.sha256(inner).hexdigest()));j+=1
 rows.append(dict(field=key,width=v.dtype.itemsize,tiles=out))
print(json.dumps(rows,indent=2))
