import json,hashlib,pathlib,numpy as np,zarr
from scipy.io import netcdf_file
d=pathlib.Path(__file__).parent
air=pathlib.Path('/tmp/zs-resume/studies/2093/air_temperature.nc')
assert hashlib.sha256(air.read_bytes()).hexdigest()=='c606b89c35970a2983b914b76df4adbb409003ef34aa7cfd7f582e41f307482b'
with netcdf_file(air,'r',mmap=False) as f:
 v=f.variables['air'];a=np.ascontiguousarray(v.data[:65],dtype='<i2');p=np.ascontiguousarray(a.astype('<f4')*getattr(v,'scale_factor',1)+getattr(v,'add_offset',0),dtype='<f4')
g=zarr.open_group(str(d/'v3'),mode='w',zarr_format=3)
def codec(c,sh,ts,bs):return zarr.codecs.BloscCodec(cname=c,shuffle=sh,typesize=ts,clevel=3,blocksize=bs)
g.create_array('blosclz-byte',data=a,chunks=(17,10,13),compressors=[codec('blosclz','shuffle',2,0)])
g.create_array('blosclz-bit',data=p,chunks=(16,8,16),compressors=[codec('blosclz','bitshuffle',4,0)])
g.create_array('blosclz-multi',data=p,chunks=(64,25,53),compressors=[codec('blosclz','bitshuffle',4,32768)])
g.create_array('blosclz-none-big',data=a,chunks=(17,10,13),serializer=zarr.codecs.BytesCodec(endian='big'),compressors=[codec('blosclz','noshuffle',2,0)])
g.create_array('sharded',data=a,chunks=(17,10,13),shards=(34,20,26),compressors=[codec('blosclz','shuffle',2,0)])
rows={}
for name,arr in g.arrays():
 raw=np.ascontiguousarray(arr[...]).tobytes();updated=np.array(arr[...],copy=True);updated[1:4,2:6,3:9]=17
 rows[name]={'logical_sha256':hashlib.sha256(raw).hexdigest(),'updated_sha256':hashlib.sha256(np.ascontiguousarray(updated).tobytes()).hexdigest(),'dtype':str(arr.dtype),'shape':list(arr.shape),'bytes':len(raw)}
files=[{'path':str(q.relative_to(d/'v3')),'size':q.stat().st_size,'sha256':hashlib.sha256(q.read_bytes()).hexdigest()} for q in sorted((d/'v3').rglob('*')) if q.is_file()]
(d/'fixture.json').write_text(json.dumps({'arrays':rows,'files':files,'zarr_version':zarr.__version__},indent=2)+'\n')
print('actual v3 BloscLZ layouts',len(rows),len(files),sum(x['size'] for x in files))
