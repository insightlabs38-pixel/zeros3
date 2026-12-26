import pathlib,sys,json,hashlib,math,itertools
import numpy as np,zarr
base=np.asarray(zarr.open_array(sys.argv[1])[:]).reshape(-1);d=pathlib.Path(sys.argv[2]);d.mkdir(exist_ok=True,parents=True);rows=[];metas=[]
for name,shape,chunks,shards,fill in [("rank3",(5,7,9),(3,4,5),(6,8,10),-3.25),("rank1",(1031,),(256,),None,np.nan),("scalar",(),(),None,0.0)]:
 x=base[:math.prod(shape)].copy().reshape(shape)
 if name=="rank3":x[:3,:4,:5]=fill
 elif name=="rank1":x[:256]=fill;x[256]=np.inf;x[257]=-np.inf;x[258]=-0.0
 p=d/name;zarr.create_array(store=str(p),data=x,chunks=chunks,shards=shards,compressors=[zarr.codecs.ZstdCodec(level=3)],serializer=zarr.codecs.BytesCodec(endian="little"),fill_value=fill,overwrite=True)
 read=np.asarray(zarr.open_array(str(p))[...]);assert np.array_equal(read.view("u4"),x.view("u4"))
 for coord in itertools.product(*(range(math.ceil(n/c)) for n,c in zip(shape,chunks))):
  a=read[tuple(slice(i*c,min((i+1)*c,n)) for i,c,n in zip(coord,chunks,shape))]
  total=nan=pos=neg=0
  for y in a.ravel():
   y=float(y)
   if math.isnan(y):nan+=1;continue
   if math.isinf(y):
    if y>0:pos+=1
    else:neg+=1
    continue
   n,z=y.as_integer_ratio();total+=(n*n)<<(298-2*(z.bit_length()-1))
  non=a[~np.isnan(a)];lo=float(non.min()) if non.size else None;hi=float(non.max()) if non.size else None
  def val(v):return None if v is None else ("+Inf" if v==math.inf else "-Inf" if v==-math.inf else str(v))
  rows.append(dict(name=name,coord=list(coord),shape=list(a.shape),count=a.size,nan=nan,pos=pos,neg=neg,acc=hex(total)[2:],lo=val(lo),hi=val(hi)))
 metas.append(dict(name=name,files=[dict(path=str(f.relative_to(p)),sha256=hashlib.sha256(f.read_bytes()).hexdigest(),bytes=f.stat().st_size) for f in sorted(p.rglob("*")) if f.is_file()]))
(d/"expected.json").write_text(json.dumps(rows,indent=2)+"\n");(d/"manifest.json").write_text(json.dumps(metas,indent=2)+"\n")
print(len(rows),"actual extra producer chunks")
