from pathlib import Path
import json,hashlib,collections
import kerchunk
from kerchunk.netCDF3 import NetCDF3ToZarr
import numpy as np,zarr,fsspec
d=Path(__file__).parent;source=Path('/tmp/zs-resume/studies/2093/air_temperature.nc')
assert hashlib.sha256(source.read_bytes()).hexdigest()=='c606b89c35970a2983b914b76df4adbb409003ef34aa7cfd7f582e41f307482b'
p=NetCDF3ToZarr(str(source),inline_threshold=100,max_chunk_size=1<<20)
try: catalog=p.translate()
finally:p.close()
refs=catalog.get('refs',catalog)
# Preserve actual producer output with original local path and a native
# local S3 source remapping only; no generated reference reconstruction.
(d/'actual.json').write_text(json.dumps(catalog,sort_keys=True,indent=2)+'\n')
local=fsspec.filesystem('reference',fo=catalog);g=zarr.open_group(local.get_mapper(''),mode='r',zarr_format=2)
arrays={}
for name,a in g.arrays():
 v=a[...];raw=np.ascontiguousarray(v,dtype=v.dtype.newbyteorder('<')).tobytes()
 arrays[name]={'shape':list(a.shape),'dtype':str(a.dtype),'bytes':len(raw),'sha256':hashlib.sha256(raw).hexdigest()}
nref=0;nbytes=0
for k,v in list(refs.items()):
 if isinstance(v,list):
  assert len(v) in (1,3)
  refs[k]=['s3://scientific/source.nc',*v[1:]]
  nref+=1
  if len(v)==3:nbytes+=v[2]
(d/'native-catalog.json').write_text(json.dumps(catalog,sort_keys=True,indent=2)+'\n')
result={'producer':kerchunk.__version__,'source_sha256':hashlib.sha256(source.read_bytes()).hexdigest(),'refs':len(refs),'range_refs':nref,'range_bytes':nbytes,'arrays':arrays,'native_catalog_sha256':hashlib.sha256((d/'native-catalog.json').read_bytes()).hexdigest()}
(d/'fixture.json').write_text(json.dumps(result,indent=2)+'\n');print(json.dumps(result,indent=2))
