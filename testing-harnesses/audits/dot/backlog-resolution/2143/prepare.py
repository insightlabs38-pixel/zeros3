from pathlib import Path
import json,hashlib,shutil
import numpy as np,zarr
from scipy.io import netcdf_file
d=Path('/tmp/zs-resume/studies/2143');raw=Path('/tmp/zs-resume/studies/2093/air_temperature.nc')
assert hashlib.sha256(raw.read_bytes()).hexdigest()=='c606b89c35970a2983b914b76df4adbb409003ef34aa7cfd7f582e41f307482b'
with netcdf_file(raw,'r',mmap=False) as f: data=np.ascontiguousarray(f.variables['air'].data[:10],dtype='<i2').reshape(-1)
root=d/'actual'
if root.exists():shutil.rmtree(root)
g=zarr.open_group(str(root),mode='w',zarr_format=3)
def digest(a):return hashlib.sha256(np.ascontiguousarray(a,dtype='<i2').tobytes()).hexdigest()
def region(lo,hi):return ','.join(f'{l}:{h}' for l,h in zip(lo,hi))
results={}
for name,shape,nextshape,chunks,shards,points in [
 ('small-plain',(1024,1024),(513,510),(8,8),None,[(0,0),(510,499),(900,900)]),
 ('small-sharded',(1024,1024),(513,510),(8,8),(32,32),[(0,0),(510,499),(900,900)]),
 ('huge',(1<<25,1<<10),(1<<24,1<<9),(32,32),None,[(0,0),((1<<24)-8,500),((1<<25)-8,1000)])]:
 kw=dict(shape=shape,chunks=chunks,dtype='<i2',fill_value=-999,compressors=[zarr.codecs.ZstdCodec(level=3,checksum=True)])
 if shards:kw['shards']=shards
 a=g.create_array(name,**kw)
 for j,(x,y) in enumerate(points):a[x:x+4,y:y+4]=data[j*16:(j+1)*16].reshape(4,4)
 finalRegions=[]
 for x,y in points[:2]:
  lo=(max(0,x-1),max(0,y-1));hi=(min(nextshape[0],x+5),min(nextshape[1],y+5))
  val=a[lo[0]:hi[0],lo[1]:hi[1]]
  finalRegions.append(dict(region=region(lo,hi),sha256=digest(val)))
 finalRegions.append(dict(region='32:36,32:36',sha256=digest(np.full((4,4),-999,dtype='<i2'))))
 res=dict(shape=list(shape),nextshape=list(nextshape),regions=finalRegions,physical=len([p for p in (root/name).rglob('*') if p.is_file()]))
 if name!='huge':res.update(old_sha=digest(a[...]),new_sha=digest(a[:nextshape[0],:nextshape[1]]))
 results[name]=res
files={str(p.relative_to(root)):hashlib.sha256(p.read_bytes()).hexdigest() for p in root.rglob('*') if p.is_file()}
(d/'fixture.json').write_text(json.dumps(dict(arrays=results,files=files),indent=2))
print(json.dumps(results,indent=2));print('actual physical files',len(files))
