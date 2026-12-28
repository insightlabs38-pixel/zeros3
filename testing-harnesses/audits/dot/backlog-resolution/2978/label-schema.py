import pathlib,sys,tiledb,numpy as np,hashlib,json
p=pathlib.Path(sys.argv[1]);weather=np.ascontiguousarray(np.load(sys.argv[2]).reshape(835,128)[:64,:32])
ctx=tiledb.Ctx(tiledb.Config({'sm.compute_concurrency_level':2,'sm.io_concurrency_level':2}))
x=tiledb.Dim(name='x',domain=(0,63),tile=16,dtype=np.int32,ctx=ctx);y=tiledb.Dim(name='y',domain=(0,31),tile=16,dtype=np.int32,ctx=ctx)
sc=tiledb.ArraySchema(domain=tiledb.Domain(x,y,ctx=ctx),attrs=[tiledb.Attr(name='v',dtype=np.int16,ctx=ctx)],dim_labels={0:{'latitude':x.create_label_schema('increasing',np.int32)},1:{'longitude':y.create_label_schema('decreasing',np.int32)}},ctx=ctx)
tiledb.Array.create(str(p),sc,ctx=ctx)
lat=np.arange(64,dtype=np.int32)*2-64;lon=100-np.arange(32,dtype=np.int32)*3
with tiledb.open(str(p),'w',ctx=ctx) as a:
 sub=tiledb.Subarray(a);sub.add_dim_range(0,(0,63));sub.add_dim_range(1,(0,31));a.write_subarray(sub,{'v':weather,'latitude':lat,'longitude':lon})
with tiledb.open(str(p),'r',ctx=ctx) as a:
 data=a.label_index(['latitude','longitude'])[int(lat[10]):int(lat[19]),int(lon[15]):int(lon[5])]
 assert np.array_equal(data['v'],weather[10:20,5:16])
 labels=[]
 for name in ('latitude','longitude'):
  x=a.schema.dim_label(name)
  labels.append(dict(name=name,fields={k:str(getattr(x,k)) for k in ('uri','label_attr_name','dim_index','label_order','label_dtype','label_cell_val_num') if hasattr(x,k)}))
print(json.dumps(dict(labels=labels,selected_shape=list(data['v'].shape),selected_sha=hashlib.sha256(data['v'].tobytes()).hexdigest(),files={str(f.relative_to(p)):[f.stat().st_size,hashlib.sha256(f.read_bytes()).hexdigest()] for f in p.rglob('*') if f.is_file()}),indent=2))
