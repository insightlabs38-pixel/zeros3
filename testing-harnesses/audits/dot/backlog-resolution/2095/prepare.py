import json,hashlib,pathlib,numpy as np,zarr
from scipy.io import netcdf_file
d=pathlib.Path(__file__).parent
air=pathlib.Path('/tmp/zs-resume/studies/2093/air_temperature.nc')
assert hashlib.sha256(air.read_bytes()).hexdigest()=='c606b89c35970a2983b914b76df4adbb409003ef34aa7cfd7f582e41f307482b'
with netcdf_file(air,'r',mmap=False) as f:
 v=f.variables['air'];p=np.ascontiguousarray(v.data[:513],dtype='<i2')
 q=np.ascontiguousarray(p.astype('<f4')*getattr(v,'scale_factor',1)+getattr(v,'add_offset',0),dtype='<f4')
g=zarr.open_group(str(d/'weather'),mode='w',zarr_format=3)
codec=zarr.codecs.ZstdCodec(level=3,checksum=True)
g.create_array('weather-plain',data=q,chunks=(37,10,17),compressors=[codec])
g.create_array('weather-sharded',data=p,chunks=(37,10,17),shards=(74,20,34),compressors=[codec])
s=g.create_array('weather-sparse',shape=p.shape,dtype='<i2',fill_value=-32768,chunks=(37,10,17),shards=(74,20,34),compressors=[codec])
s[0:15,:,:]=p[0:15];s[-11:,:,:]=p[-11:]
out={}
for prefix,root in [('owner',pathlib.Path('/tmp/zs-resume/studies/2093/zarr')),('weather',d/'weather')]:
 a={}
 for meta in sorted(root.rglob('zarr.json')):
  doc=json.loads(meta.read_text())
  if doc.get('node_type')!='array':continue
  q=zarr.open_array(str(meta.parent),mode='r');raw=np.ascontiguousarray(q[...]).tobytes(order='C');key=str(meta.parent.relative_to(root));a['' if key=='.' else key]=dict(sha256=hashlib.sha256(raw).hexdigest(),size=len(raw),shape=list(q.shape),dtype=str(q.dtype))
 out[prefix]=a
out['weather_files']=[dict(path=str(p.relative_to(d/'weather')),size=p.stat().st_size,sha256=hashlib.sha256(p.read_bytes()).hexdigest()) for p in sorted((d/'weather').rglob('*')) if p.is_file()]
(d/'fixture.json').write_text(json.dumps(out,indent=2)+'\n')
print('owner arrays',len(out['owner']),'weather arrays',len(out['weather']),'weather physical files',len(out['weather_files']),sum(x['size'] for x in out['weather_files']))
