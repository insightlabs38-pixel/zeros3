import tiledb,numpy as np,pathlib,sys,json,hashlib
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True)
ctx=tiledb.Ctx(tiledb.Config({'sm.compute_concurrency_level':2,'sm.io_concurrency_level':2}))
weather=np.load(sys.argv[2]);results=[]
def add(name,schema):
 p=root/name
 if not p.exists():tiledb.Array.create(str(p),schema,ctx=ctx)
 with tiledb.open(str(p),'r',ctx=ctx) as a:
  sc=a.schema;dims=[dict(name=d.name,dtype=str(d.dtype),domain=[str(v) for v in d.domain],tile=str(d.tile),var=d.isvar) for d in sc.domain]
  attrs=[dict(name=d.name,dtype=str(d.dtype),nullable=d.isnullable,var=d.isvar,fill=None if d.isnullable else np.asarray(d.fill).tobytes().hex(),enum=d.enum_label) for d in (sc.attr(i) for i in range(sc.nattr))]
  results.append(dict(name=name,sparse=sc.sparse,capacity=sc.capacity,dims=dims,attrs=attrs,files={str(f.relative_to(p)):[f.stat().st_size,hashlib.sha256(f.read_bytes()).hexdigest()] for f in (p/'__schema').rglob('*') if f.is_file()}))
d=tiledb.Domain(tiledb.Dim(name='station',dtype='ascii',ctx=ctx),tiledb.Dim(name='row',domain=(0,834),tile=64,dtype=np.int32,ctx=ctx),ctx=ctx)
sc=tiledb.ArraySchema(domain=d,attrs=[tiledb.Attr(name='v',dtype=np.int16,nullable=True,ctx=ctx),tiledb.Attr(name='label',dtype='ascii',var=True,ctx=ctx)],sparse=True,ctx=ctx)
add('sparse-var',sc)
d=tiledb.Domain(tiledb.Dim(name='row',domain=(0,834),tile=64,dtype=np.int32,ctx=ctx),ctx=ctx)
enum=tiledb.Enumeration('classes',False,['low','mid','high'],ctx=ctx)
sc=tiledb.ArraySchema(domain=d,attrs=[tiledb.Attr(name='class',dtype=np.uint8,enum_label='classes',ctx=ctx)],sparse=True,enums=[enum],ctx=ctx)
add('enumeration',sc)
d=tiledb.Domain(tiledb.Dim(name='row',domain=(0,834),tile=64,dtype=np.int32,ctx=ctx),tiledb.Dim(name='col',domain=(0,127),tile=32,dtype=np.int32,ctx=ctx),ctx=ctx)
sc=tiledb.ArraySchema(domain=d,attrs=[tiledb.Attr(name='v',dtype=np.int16,ctx=ctx)],sparse=True,ctx=ctx)
rect=tiledb.NDRectangle(ctx,d);rect.set_range(0,10,150);rect.set_range(1,5,60)
current=tiledb.CurrentDomain(ctx);current.set_ndrectangle(rect);sc.set_current_domain(current)
add('current-domain',sc)
print(json.dumps(results,indent=2))
