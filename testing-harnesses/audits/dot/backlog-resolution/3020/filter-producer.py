import pathlib,sys,json,hashlib,tiledb,numpy as np
root=pathlib.Path(sys.argv[1]);ctx=tiledb.Ctx(tiledb.Config({'sm.compute_concurrency_level':2,'sm.io_concurrency_level':2}))
with tiledb.open(sys.argv[2],'r',timestamp=3000,ctx=ctx) as a:d=a[:]
v=np.asarray(d['v'][:4097],dtype='<i2');n=len(v);assert n==4097
filters={'raw':[], 'gzip':[tiledb.GzipFilter(level=3,ctx=ctx)],'zstd':[tiledb.ZstdFilter(level=3,ctx=ctx)],'lz4':[tiledb.LZ4Filter(level=3,ctx=ctx)],'rle':[tiledb.RleFilter(ctx=ctx)],'bzip2':[tiledb.Bzip2Filter(level=3,ctx=ctx)],'byte_zstd':[tiledb.ByteShuffleFilter(ctx=ctx),tiledb.ZstdFilter(level=3,ctx=ctx)],'bit_zstd':[tiledb.BitShuffleFilter(ctx=ctx),tiledb.ZstdFilter(level=3,ctx=ctx)],'delta_zstd':[tiledb.DoubleDeltaFilter(ctx=ctx),tiledb.ZstdFilter(level=3,ctx=ctx)]}
dim=tiledb.Dim(name='row',domain=(0,n-1),tile=1024,dtype=np.int32,ctx=ctx);sc=tiledb.ArraySchema(domain=tiledb.Domain(dim,ctx=ctx),attrs=[tiledb.Attr(name=k,dtype=np.int16,filters=tiledb.FilterList(f,ctx=ctx),ctx=ctx) for k,f in filters.items()],sparse=True,capacity=1024,ctx=ctx);tiledb.Array.create(str(root),sc,ctx=ctx)
with tiledb.open(str(root),'w',timestamp=1000,ctx=ctx) as a:a[np.arange(n,dtype=np.int32)]={k:v for k in filters}
with tiledb.open(str(root),'r',timestamp=1000,ctx=ctx) as a:
 d=a[:];assert np.array_equal(d['row'],np.arange(n));assert all(np.array_equal(d[k],v) for k in filters)
files={str(p.relative_to(root)):[p.stat().st_size,hashlib.sha256(p.read_bytes()).hexdigest()] for p in root.rglob('*') if p.is_file()};print(json.dumps(dict(cells=n,names=list(filters),tiles=[hashlib.sha256(v[i:i+1024].tobytes()).hexdigest() for i in range(0,n,1024)],values_sha=hashlib.sha256(v.tobytes()).hexdigest(),files=files),indent=2))
