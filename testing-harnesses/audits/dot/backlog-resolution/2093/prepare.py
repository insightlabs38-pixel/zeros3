import hashlib,json,pathlib,struct,numpy as np,zarr
d=pathlib.Path(__file__).parent
out=d/'numeric';out.mkdir(exist_ok=True);rows=[]
def put(name,raw,source):
 p=out/(name+'.bin');p.write_bytes(raw);rows.append({'file':p.name,'size':len(raw),'sha256':hashlib.sha256(raw).hexdigest(),'source':source})
for meta in sorted((d/'zarr').rglob('zarr.json')):
 doc=json.loads(meta.read_text())
 if doc.get('node_type')!='array':continue
 arr=zarr.open_array(str(meta.parent),mode='r');raw=np.ascontiguousarray(arr[...]).tobytes(order='C')
 if raw:put('zarr-'+str(meta.parent.relative_to(d/'zarr')).replace('/','-'),raw,'owner DF217 zarr-python fixture '+str(meta.parent.relative_to(d/'zarr')))
from scipy.io import netcdf_file
air=d/'air_temperature.nc'
assert hashlib.sha256(air.read_bytes()).hexdigest()=='c606b89c35970a2983b914b76df4adbb409003ef34aa7cfd7f582e41f307482b'
with netcdf_file(air,'r',mmap=False) as f:
 v=f.variables['air']; a=v.data
 for j,off in enumerate([0,700,1400,2200]):
  q=np.ascontiguousarray(a[off:off+256],dtype='<i2')
  put('air-int16-'+str(j),q.tobytes(),f'actual Xarray air_temperature.nc packed int16 time {off}:{off+256}')
  q=np.ascontiguousarray(a[off:off+128].astype('<f4')*getattr(v,'scale_factor',1)+getattr(v,'add_offset',0),dtype='<f4')
  put('air-f32-'+str(j),q.tobytes(),f'actual air temperature physical values time {off}:{off+128}')
 q=np.ascontiguousarray(a[0:256].transpose(1,2,0),dtype='<i2')
 put('air-timeseries',q.tobytes(),'actual air temperature reordered into point-local time series')
p=pathlib.Path('/tmp/zs-resume/studies/1939/data/vectors.bin');raw=p.read_bytes()
for j,off in enumerate([0,2<<20,6<<20,10<<20]):put('actual-vector-'+str(j),raw[off:off+(512<<10)],str(p.name)+' study1939 offset '+str(off))
for j,p in enumerate(sorted(pathlib.Path('/tmp/zs-resume/studies/1872/data').glob('*.safetensors'))):
 raw=p.read_bytes();n=struct.unpack_from('<Q',raw)[0];h=json.loads(raw[8:8+n]);body=8+n
 tensors=sorted(((k,v) for k,v in h.items() if k!='__metadata__' and v['data_offsets'][1]-v['data_offsets'][0]>=65536),key=lambda x:x[0])
 for i,(k,v) in enumerate(tensors[:3]):
  lo,hi=v['data_offsets'];put(f'actual-weight-{j}-{i}',raw[body+lo:body+min(hi,lo+(512<<10))],p.name+' '+k+' '+v.get('dtype',''))
(d/'numeric-manifest.json').write_text(json.dumps({'zarr_version':zarr.__version__,'numpy_version':np.__version__,'files':rows},indent=2)+'\n')
print('actual raw arrays and numeric slices',len(rows),sum(x['size'] for x in rows))
