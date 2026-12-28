import pathlib,sys,tiledb,numpy as np,json,hashlib
p=pathlib.Path(sys.argv[1]);ctx=tiledb.Ctx(tiledb.Config({'sm.compute_concurrency_level':2,'sm.io_concurrency_level':2}))
d=tiledb.Domain(tiledb.Dim(name='station',dtype='ascii',ctx=ctx),tiledb.Dim(name='row',domain=(0,834),tile=64,dtype=np.int32,ctx=ctx),ctx=ctx)
sc=tiledb.ArraySchema(domain=d,attrs=[tiledb.Attr(name='v',dtype=np.int16,ctx=ctx)],sparse=True,ctx=ctx)
rect=tiledb.NDRectangle(ctx,d);rect.set_range(0,'alfa','zulu');rect.set_range(1,20,250)
cur=tiledb.CurrentDomain(ctx);cur.set_ndrectangle(rect);sc.set_current_domain(cur);tiledb.Array.create(str(p),sc,ctx=ctx)
with tiledb.open(str(p),'r',ctx=ctx) as a:
 r=a.schema.current_domain.ndrectangle
 values=[r.range(0),r.range(1)];print(json.dumps(dict(ranges=[[str(v) for v in x] for x in values],files={str(f.relative_to(p)):[f.stat().st_size,hashlib.sha256(f.read_bytes()).hexdigest()] for f in (p/'__schema').iterdir() if f.is_file()}),indent=2))
