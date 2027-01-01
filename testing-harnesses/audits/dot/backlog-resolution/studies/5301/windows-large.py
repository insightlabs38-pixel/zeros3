import hashlib,json,pathlib
import netCDF4 as nc,numpy as np
root=pathlib.Path(__file__).resolve().parents[1]
meta=json.loads((root/'5292/out/oracle.json').read_bytes());types={1:'i1',2:'S1',3:'i2',4:'i4',5:'f4',6:'f8',7:'u1',8:'u2',9:'u4',10:'i8',11:'u8'}
rows=[]
for f in meta:
 if f['file'] not in ('pydata-xarray-data-air_temperature.nc','pydata-xarray-data-eraint_uvz.nc','cdf1-multi.nc','cdf2-single-i2.nc','cdf5-multi.nc','cdf5-single-char.nc'):continue
 path=pathlib.Path('/tmp/zs-netcdf5292-originals')/f['file']
 if not path.exists():path=pathlib.Path('/tmp/zs-netcdf5292-produced')/f['file']
 with nc.Dataset(path) as d:
  d.set_auto_maskandscale(False);d.set_auto_chartostring(False)
  for v in f['variables']:
   s=v['schema'];shape=s['shape'];a=d.variables[s['name']];dtype=np.dtype(types[s['type']]).newbyteorder('>')
   for name in ('full','middle-outer','limited-inner','one-record'):
    lo=[0]*len(shape);hi=shape.copy()
    if name=='middle-outer' and shape:lo[0]=shape[0]//3;hi[0]=2*shape[0]//3
    if name=='limited-inner' and shape:hi[-1]=min(shape[-1],3)
    if name=='one-record' and shape:hi[0]=min(1,shape[0])
    raw=np.asarray(a[tuple(slice(x,y) for x,y in zip(lo,hi))] if shape else a[()]).astype(dtype,copy=False).tobytes()
    rows.append({'file':f['file'],'variable':s['name'],'case':name,'lo':lo,'hi':hi,'bytes':len(raw),'sha256':hashlib.sha256(raw).hexdigest()})
(root/'5301/out/large-windows.json').write_text(json.dumps(rows,indent=2)+'\n')
print('cases',len(rows),'bytes',sum(r['bytes'] for r in rows))
