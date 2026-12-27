from pathlib import Path
import shutil,json,hashlib
import zarr,numpy as np
from zarr.core.sync import sync
base=Path('/tmp/zs-resume/studies');d=base/'2164';root=d/'actual'
if root.exists():shutil.rmtree(root)
g=zarr.open_group(str(root),mode='w',zarr_format=3)
def digest(x):return hashlib.sha256(np.ascontiguousarray(x,dtype='<i2').tobytes()).hexdigest()
def region(lo,hi):return ','.join(f'{l}:{h}' for l,h in zip(lo,hi))
def expected_regions(a,target,starts):
 old=tuple(a.shape);checks=[]
 for lo,hi in starts:
  if any(l>=min(h,n) for l,h,n in zip(lo,hi,target)):continue
  hi=tuple(min(h,n) for h,n in zip(hi,target));e=np.full(tuple(h-l for h,l in zip(hi,lo)),a.fill_value,dtype='<i2')
  over=tuple(min(h,n) for h,n in zip(hi,old))
  if all(l<h for l,h in zip(lo,over)):e[tuple(slice(0,h-l) for l,h in zip(lo,over))]=a[tuple(slice(l,h) for l,h in zip(lo,over))]
  checks.append(dict(region=region(lo,hi),sha256=digest(e)))
 return checks
fx={}
for name,src,small,target in [('grow',base/'2143/actual/small-sharded',(513,510),(1024,1024)),('mixed',base/'2143/actual/small-sharded',(513,510),(700,400)),('weather',base/'2095/weather/weather-sharded',None,(532,31,62))]:
 p=root/name;shutil.copytree(src,p);a=zarr.open_array(str(p),mode='r+')
 if small:sync(a._async_array.resize(small,delete_outside_chunks=False));a=zarr.open_array(str(p),mode='r+')
 old=np.asarray(a[...]);e=np.full(target,a.fill_value,dtype='<i2');over=tuple(min(x,y) for x,y in zip(old.shape,target));e[tuple(slice(0,n) for n in over)]=old[tuple(slice(0,n) for n in over)]
 starts=[(tuple(0 for _ in target),tuple(4 for _ in target)),(tuple(max(0,n-4) for n in a.shape),tuple(n+4 for n in a.shape))]
 if name=='grow':starts.append(((899,899),(906,906)))
 fx[name]=dict(shape=list(a.shape),nextshape=list(target),regions=expected_regions(a,target,starts),old_sha=digest(old),new_sha=digest(e))
h=g.create_array('huge',shape=(1<<25,1<<10),chunks=(32,32),shards=(128,128),dtype='<i2',fill_value=-999,compressors=[zarr.codecs.ZstdCodec(level=3,checksum=True)])
orig=zarr.open_array(str(base/'2110/v2/raw-c'),mode='r')[...].reshape(-1)
pts=[(0,0),((1<<24)-8,500),((1<<25)-8,1000)]
for i,(x,y) in enumerate(pts):h[x:x+4,y:y+4]=orig[i*16:(i+1)*16].reshape(4,4)
sync(h._async_array.resize((1<<24,1<<9),delete_outside_chunks=False));h=zarr.open_array(str(root/'huge'),mode='r+')
target=(1<<25,1<<10);starts=[((max(0,x-1),max(0,y-1)),(x+5,y+5))for x,y in pts];starts.append(((32,32),(36,36)))
fx['huge']=dict(shape=list(h.shape),nextshape=list(target),regions=expected_regions(h,target,starts))
g.create_array('zero',shape=(0,4),dtype='<i2',chunks=(2,2),shards=(4,4),fill_value=-999,compressors=[zarr.codecs.ZstdCodec(level=3,checksum=True)])
fx['zero']=dict(shape=[0,4],nextshape=[8,4],regions=[dict(region='0:8,0:4',sha256=digest(np.full((8,4),-999,dtype='<i2')))],old_sha=digest(np.empty((0,4),dtype='<i2')),new_sha=digest(np.full((8,4),-999,dtype='<i2')))
files={str(p.relative_to(root)):hashlib.sha256(p.read_bytes()).hexdigest() for p in root.rglob('*') if p.is_file()}
(d/'fixture.json').write_text(json.dumps(dict(arrays=fx,files=files),indent=2));print(json.dumps(fx,indent=2));print('actual physical files',len(files))
