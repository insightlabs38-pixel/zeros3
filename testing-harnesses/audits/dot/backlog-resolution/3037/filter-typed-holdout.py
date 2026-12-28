import pathlib,sys,json,hashlib,tiledb,numpy as np
root=pathlib.Path(sys.argv[1]);ctx=tiledb.Ctx(tiledb.Config({'sm.compute_concurrency_level':2,'sm.io_concurrency_level':2}))
with tiledb.open(sys.argv[2],'r',timestamp=3000,ctx=ctx) as a:d=a[:]
base=np.asarray(d['v'][:12001],dtype='<i2');n=len(base);assert n==12001
v32=(base.astype('i8')*16384+np.arange(n)).astype('<i4');v64=(base.astype('f8')/100.0+np.arange(n,dtype='f8')/1024.0).astype('<f8')
# Large capacity causes multiple physical chunks, with 1- and non-multiple-of-8 tails.
fields={'raw32':(v32,[]),'byte32':(v32,[tiledb.ByteShuffleFilter(ctx=ctx),tiledb.ZstdFilter(level=3,ctx=ctx)]),'bit32':(v32,[tiledb.BitShuffleFilter(ctx=ctx),tiledb.ZstdFilter(level=3,ctx=ctx)]),'raw64':(v64,[]),'byte64':(v64,[tiledb.ByteShuffleFilter(ctx=ctx),tiledb.ZstdFilter(level=3,ctx=ctx)]),'bit64':(v64,[tiledb.BitShuffleFilter(ctx=ctx),tiledb.ZstdFilter(level=3,ctx=ctx)]),'sha_zstd':(v64,[tiledb.ChecksumSHA256Filter(ctx=ctx),tiledb.ZstdFilter(level=3,ctx=ctx)]),'zstd_sha':(v64,[tiledb.ZstdFilter(level=3,ctx=ctx),tiledb.ChecksumSHA256Filter(ctx=ctx)])}
dim=tiledb.Dim(name='row',domain=(0,n-1),tile=9000,dtype=np.int32,ctx=ctx);schema=tiledb.ArraySchema(domain=tiledb.Domain(dim,ctx=ctx),attrs=[tiledb.Attr(name=k,dtype=v.dtype,filters=tiledb.FilterList(fs,ctx=ctx),ctx=ctx) for k,(v,fs) in fields.items()],sparse=True,capacity=9000,ctx=ctx);tiledb.Array.create(str(root),schema,ctx=ctx)
with tiledb.open(str(root),'w',timestamp=1000,ctx=ctx) as a:a[np.arange(n,dtype='i4')]={k:v for k,(v,_) in fields.items()}
with tiledb.open(str(root),'r',timestamp=1000,ctx=ctx) as a:
 data=a[:];assert all(data[k].tobytes()==v.tobytes() for k,(v,_) in fields.items())
files={str(p.relative_to(root)):[p.stat().st_size,hashlib.sha256(p.read_bytes()).hexdigest()] for p in root.rglob('*') if p.is_file()};print(json.dumps(dict(cells=n,fields=[dict(name=k,width=v.dtype.itemsize,tiles=[hashlib.sha256(v[i:i+9000].tobytes()).hexdigest() for i in range(0,n,9000)],sha=hashlib.sha256(v.tobytes()).hexdigest()) for k,(v,_) in fields.items()],files=files),indent=2))
