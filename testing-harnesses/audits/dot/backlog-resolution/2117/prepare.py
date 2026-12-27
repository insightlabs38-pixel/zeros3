import pathlib,json,hashlib,collections,numpy as np,h5py,kerchunk,kerchunk.hdf,zarr,fsspec
from scipy.io import netcdf_file
p=pathlib.Path(__file__).parent;air=p.parent/'2093/air_temperature.nc';assert hashlib.sha256(air.read_bytes()).hexdigest()=='c606b89c35970a2983b914b76df4adbb409003ef34aa7cfd7f582e41f307482b'
with netcdf_file(air,'r',mmap=False) as f:
 v=f.variables['air'];a=np.ascontiguousarray(v.data[:129],dtype='<i2');phys=np.ascontiguousarray(a.astype('<f4')*getattr(v,'scale_factor',1)+getattr(v,'add_offset',0),dtype='<f4')
source=p/'actual.h5';raw_expected={}
with h5py.File(source,'w',libver='latest') as f:
 f.create_dataset('raw',data=a)
 f.create_dataset('gzip',data=phys,chunks=(17,10,13),compression='gzip',compression_opts=3)
 f.create_dataset('shuffle',data=a,chunks=(16,8,16),compression='gzip',compression_opts=4,shuffle=True)
 s=f.create_dataset('sparse',shape=a.shape,dtype='<i2',chunks=(17,10,13),compression='gzip',compression_opts=3,fillvalue=-999);s[:10]=a[:10]
 for name in f:
  x=f[name];v=x[...];raw=np.ascontiguousarray(v,dtype=v.dtype.newbyteorder('<')).tobytes();raw_expected[name]={'shape':list(v.shape),'bytes':len(raw),'sha256':hashlib.sha256(raw).hexdigest()}
cat=kerchunk.hdf.SingleHdf5ToZarr(str(source),inline_threshold=0,error='raise').translate();refs=cat['refs'];(p/'actual.json').write_text(json.dumps(cat,sort_keys=True,indent=2)+'\n')
g=zarr.open_group(fsspec.filesystem('reference',fo=cat).get_mapper(''),mode='r',zarr_format=2)
with h5py.File(source,'r') as f:
 for name,arr in g.arrays():
  v=arr[...];raw=np.ascontiguousarray(v,dtype=v.dtype.newbyteorder('<')).tobytes();want=raw_expected[name];assert hashlib.sha256(raw).hexdigest()==want['sha256'],name
  x=f[name];ranges={}
  if x.chunks is None:ranges['.'.join('0' for _ in x.shape)]=(x.id.get_offset(),x.id.get_storage_size())
  else:
   for j in range(x.id.get_num_chunks()):
    q=x.id.get_chunk_info(j);key='.'.join(str(i//c) for i,c in zip(q.chunk_offset,x.chunks));ranges[key]=(q.byte_offset,q.size)
  actual={k[len(name)+1:]:tuple(v[1:]) for k,v in refs.items() if k.startswith(name+'/') and isinstance(v,list)}
  assert actual==ranges,(name,len(actual),len(ranges),list(set(actual.items())^set(ranges.items()))[:4])
  want['ranges']=len(actual);want['encoded_bytes']=sum(n for _,n in actual.values());want['metadata']=json.loads(refs[name+'/.zarray']);print(name,'ranges',len(actual),'encoded',want['encoded_bytes'],'logical',want['bytes'])
assert set(raw_expected)==set(n for n,_ in g.arrays())
for k,v in list(refs.items()):
 if isinstance(v,list):refs[k]=['s3://scientific/source.h5',*v[1:]]
(p/'native-catalog.json').write_text(json.dumps(cat,sort_keys=True,indent=2)+'\n')
r={'h5py':h5py.__version__,'hdf5':h5py.version.hdf5_version,'kerchunk':kerchunk.__version__,'source_bytes':source.stat().st_size,'source_sha256':hashlib.sha256(source.read_bytes()).hexdigest(),'refs':len(refs),'range_refs':sum(x['ranges'] for x in raw_expected.values()),'range_bytes':sum(x['encoded_bytes'] for x in raw_expected.values()),'arrays':raw_expected,'native_catalog_sha256':hashlib.sha256((p/'native-catalog.json').read_bytes()).hexdigest()}
(p/'fixture.json').write_text(json.dumps(r,indent=2)+'\n');print('source',r['source_bytes'],'refs',r['refs'],'range bytes',r['range_bytes'])
