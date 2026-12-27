import json,hashlib,pathlib,numpy as np,zarr,numcodecs
from scipy.io import netcdf_file
d=pathlib.Path(__file__).parent
air=pathlib.Path('/tmp/zs-resume/studies/2093/air_temperature.nc')
assert hashlib.sha256(air.read_bytes()).hexdigest()=='c606b89c35970a2983b914b76df4adbb409003ef34aa7cfd7f582e41f307482b'
with netcdf_file(air,'r',mmap=False) as f:
 v=f.variables['air'];a=np.ascontiguousarray(v.data[:65],dtype='<i2');phys=np.ascontiguousarray(a.astype('<f4')*getattr(v,'scale_factor',1)+getattr(v,'add_offset',0),dtype='<f4')
g=zarr.open_group(str(d/'v2'),mode='w',zarr_format=2)
def create(name,data,compressor,order='C',sep='.',fill=0):
 return g.create_array(name,data=data,chunks=tuple(min(x,y) for x,y in zip(data.shape,(17,10,13))),compressors=compressor,filters=None,order=order,chunk_key_encoding={'name':'v2','separator':sep},fill_value=fill)
create('raw-c',a,None)
create('gzip-f',np.asfortranarray(phys.astype('>f4')),numcodecs.GZip(level=3),order='F',sep='/')
create('zstd-c',a,numcodecs.Zstd(level=3),sep='/')
create('zlib-f',np.asfortranarray(a.astype('>i2')),numcodecs.Zlib(level=5),order='F')
create('blosc-lz4',a,numcodecs.Blosc(cname='lz4',clevel=5,shuffle=numcodecs.Blosc.SHUFFLE))
create('blosc-zstd',phys,numcodecs.Blosc(cname='zstd',clevel=3,shuffle=numcodecs.Blosc.BITSHUFFLE),sep='/')
g.create_array('blosc-bit-aligned',data=phys,chunks=(16,8,16),compressors=numcodecs.Blosc(cname='zstd',clevel=3,shuffle=numcodecs.Blosc.BITSHUFFLE),filters=None,fill_value=0)
g.create_array('blosc-lz4-multi',data=a,chunks=(64,25,53),compressors=numcodecs.Blosc(cname='lz4',clevel=5,shuffle=numcodecs.Blosc.SHUFFLE,blocksize=32768),filters=None,fill_value=0)
g.create_array('blosc-zstd-multi',data=phys,chunks=(64,25,53),compressors=numcodecs.Blosc(cname='zstd',clevel=3,shuffle=numcodecs.Blosc.BITSHUFFLE,blocksize=32768),filters=None,fill_value=0)

q=g.create_array('sparse',shape=a.shape,dtype='<i2',chunks=(17,10,13),compressors=numcodecs.Zstd(level=3),filters=None,fill_value=-999);q[:10]=a[:10]
rows={}
for meta in sorted((d/'v2').rglob('.zarray')):
 p=meta.parent;q=zarr.open_array(str(p),mode='r');v=q[...];raw=np.ascontiguousarray(v,dtype=v.dtype.newbyteorder('<')).tobytes()
 files=[x for x in p.rglob('*') if x.is_file() and not x.name.startswith('.')]
 rows[p.name]={'metadata':json.loads(meta.read_text()),'logical_sha256':hashlib.sha256(raw).hexdigest(),'logical_bytes':len(raw),'chunk_files':len(files),'chunk_bytes':sum(x.stat().st_size for x in files)}
manifest={'source_sha256':'c606b89c35970a2983b914b76df4adbb409003ef34aa7cfd7f582e41f307482b','zarr_version':zarr.__version__,'numcodecs_version':numcodecs.__version__,'arrays':rows,'files':[{'path':str(x.relative_to(d/'v2')),'size':x.stat().st_size,'sha256':hashlib.sha256(x.read_bytes()).hexdigest()} for x in sorted((d/'v2').rglob('*')) if x.is_file()]}
(d/'fixture.json').write_text(json.dumps(manifest,indent=2)+'\n')
for k,r in rows.items():print(k,r['metadata']['dtype'],r['metadata']['order'],r['metadata'].get('dimension_separator'),r['chunk_files'],r['chunk_bytes'])
