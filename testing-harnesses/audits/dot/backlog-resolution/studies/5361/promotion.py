import pathlib,hashlib,json,numpy as np,netCDF4 as nc,warnings,itertools
out=pathlib.Path(__file__).parent/'out';root=pathlib.Path('/tmp/zs-cdf5361');root.mkdir(exist_ok=True)
p=root/'mixed-promotion.nc'
rawtypes=('i1','i2','i4','i8','u1','u4','u8','f4','f8')
combos=(('f4','f8'),('f8','f4'),('f4','i4'),('f8','i8'),('i2','f4'),('i4','f8'),('f4',None),(None,'f4'),('f8','f8'),('f4','f4'))
with nc.Dataset(p,'w',format='NETCDF3_64BIT_DATA')as d:
 d.createDimension('n',9)
 for typ,combo in itertools.product(rawtypes,combos):
  dtype=np.dtype(typ);name=typ+'_'+str(combo[0])+'_'+str(combo[1])
  v=d.createVariable(name,typ,('n',));v.set_auto_maskandscale(False)
  if dtype.kind in 'iu':
   info=np.iinfo(dtype);a=[info.min,info.min+1,0,1,2,info.max//2,info.max-2,info.max-1,info.max]
  else:a=[-100,-1,-0.,0.,.1,1.,3.25,100.,1e6]
  v[:]=np.asarray(a,dtype=dtype)
  scale,offset=combo
  if scale:v.scale_factor=np.array(.125 if scale[0]=='f' else 2,dtype=scale)[()]
  if offset:v.add_offset=np.array(273.15 if offset[0]=='f' else 20,dtype=offset)[()]
def enc(a):
 a=np.asarray(a);return np.ascontiguousarray(a.astype(a.dtype.newbyteorder('>'),copy=False)).tobytes()
def promote(a,attrs):
 vals=a.copy();steps=[]
 for n in ('scale_factor','add_offset'):
  if n not in attrs:continue
  x=np.asarray(attrs[n]);typ=np.result_type(vals.dtype,x.dtype)
  if typ.kind!='f':
   # An integer stage before a floating stage is not automatically safe; promote using final declared floating type.
   later=np.asarray(attrs.get('add_offset',0)) if n=='scale_factor'else np.array(0)
   if later.dtype.kind!='f':return 'integer-only',None,None
   typ=np.result_type(vals.dtype,later.dtype,x.dtype)
  if x.dtype.kind in 'iu':
   cast=x.astype(typ)
   if not np.all(cast.astype(x.dtype)==x):return 'integer-attribute-inexact',None,None
  fn=np.multiply if n=='scale_factor'else np.add
  vals=fn(vals.astype(typ),x.astype(typ),dtype=typ);steps.append(str(typ))
 return 'ok',vals,steps
results=[]
files=[p,pathlib.Path('/tmp/zs-netcdf5292-originals/scipy-scipy-example_2.nc'),pathlib.Path('/tmp/zs-netcdf5292-originals/Unidata-netcdf-c-ref_nccopy3_subset.nc'),pathlib.Path('/tmp/zs-netcdf5292-originals/pydata-xarray-data-air_temperature.nc')]
for file in files:
 with nc.Dataset(file)as d:
  for n,v in d.variables.items():
   attrs={x:v.getncattr(x)for x in ('scale_factor','add_offset')if x in v.ncattrs()}
   if not attrs:continue
   v.set_auto_maskandscale(False);raw=np.asarray(v[...])
   with warnings.catch_warnings():
    warnings.simplefilter('ignore');v.set_auto_maskandscale(True);actual=np.ma.asarray(v[...])
   mask=np.ma.getmaskarray(actual);status,data,step=promote(raw,attrs)
   r={'file':file.name,'var':n,'raw_type':raw.dtype.str,'n':raw.size,'attrs':{k:np.asarray(a).dtype.str for k,a in attrs.items()},'status':status,'actual_type':actual.dtype.str,'valid':int(np.sum(~mask))}
   if status=='ok':
    r.update({'steps':step,'type':data.dtype.str,'equal':enc(data[~mask])==enc(np.asarray(actual.data)[~mask]),'model_sha':hashlib.sha256(enc(data[~mask])).hexdigest(),'actual_sha':hashlib.sha256(enc(np.asarray(actual.data)[~mask])).hexdigest()})
   results.append(r);print(file.name,n,r['raw_type'],r['attrs'],status,r.get('type'),r.get('actual_type'),r.get('equal'),flush=True)
(out/'promotion.json').write_text(json.dumps(results,indent=2)+'\n')
(out/'producer.json').write_text(json.dumps({'name':p.name,'sha256':hashlib.sha256(p.read_bytes()).hexdigest(),'bytes':p.stat().st_size},indent=2)+'\n')
