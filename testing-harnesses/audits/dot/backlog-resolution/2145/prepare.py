from pathlib import Path
import shutil,json,hashlib
import zarr,numpy as np
base=Path('/tmp/zs-resume/studies/2143/actual');d=Path('/tmp/zs-resume/studies/2145');root=d/'actual'
if root.exists():shutil.rmtree(root)
g=zarr.open_group(str(root),mode='w',zarr_format=3)
def digest(x):return hashlib.sha256(np.ascontiguousarray(x,dtype='<i2').tobytes()).hexdigest()
def region(lo,hi):return ','.join(f'{l}:{h}' for l,h in zip(lo,hi))
fx={}
for name,src,small,target in [('grow','small-plain',(513,510),(1024,1024)),('mixed','small-plain',(513,510),(700,400)),('huge','huge',(1<<24,1<<9),(1<<25,1<<10))]:
 p=root/name;shutil.copytree(base/src,p);a=zarr.open_array(str(p),mode='r+');before={str(f.relative_to(p)) for f in p.rglob('*') if f.is_file()}
 if name=='huge':
  from zarr.core.sync import sync
  sync(a._async_array.resize(small,delete_outside_chunks=False))
  a=zarr.open_array(str(p),mode='r+')
 else:a.resize(small)
 after={str(f.relative_to(p)) for f in p.rglob('*') if f.is_file()}
 stale=sorted(before-after)
 if name=='huge':
  stale=[k for k in sorted(before) if k.startswith('c/') and any(int(v)*w>=s for v,w,s in zip(k.split('/')[1:],a.chunks,small))]
 # Deliberately restore external out-of-grid files in the owned fixture, as
 # may occur with an externally retained old chunk directory. Native grow
 # must not silently expose these.
 for k in stale:
  (p/k).parent.mkdir(parents=True,exist_ok=True);shutil.copyfile(base/src/k,p/k)
 checks=[]
 near=(510,499) if name!='huge' else ((1<<24)-8,500)
 far=(900,900) if name!='huge' else ((1<<25)-8,1000)
 for x,y in ((0,0),near,far,(32,32)):
  if x>=target[0] or y>=target[1]:continue
  lo=(max(0,x-1),max(0,y-1));hi=(min(target[0],x+7),min(target[1],y+7))
  e=np.full((hi[0]-lo[0],hi[1]-lo[1]),-999,dtype='<i2')
  overlap=(min(hi[0],small[0]),min(hi[1],small[1]))
  if all(l<h for l,h in zip(lo,overlap)):
   e[:overlap[0]-lo[0],:overlap[1]-lo[1]]=a[lo[0]:overlap[0],lo[1]:overlap[1]]
  checks.append(dict(region=region(lo,hi),sha256=digest(e)))
 rec=dict(shape=list(small),nextshape=list(target),regions=checks,stale=stale,fill=-999)
 if name!='huge':
  old=np.asarray(a[...]);expected=np.full(target,-999,dtype='<i2');overlap=tuple(min(x,y) for x,y in zip(small,target));expected[:overlap[0],:overlap[1]]=old[:overlap[0],:overlap[1]];rec.update(old_sha=digest(old),new_sha=digest(expected))
 fx[name]=rec
g.create_array('zero',shape=(0,4),dtype='<i2',chunks=(2,2),fill_value=-999,compressors=[zarr.codecs.ZstdCodec(level=3,checksum=True)])
fx['zero']=dict(shape=[0,4],nextshape=[8,4],regions=[dict(region='0:8,0:4',sha256=digest(np.full((8,4),-999,dtype='<i2')))],old_sha=digest(np.empty((0,4),dtype='<i2')),new_sha=digest(np.full((8,4),-999,dtype='<i2')),stale=[])
files={str(p.relative_to(root)):hashlib.sha256(p.read_bytes()).hexdigest() for p in root.rglob('*') if p.is_file()}
(d/'fixture.json').write_text(json.dumps(dict(arrays=fx,files=files),indent=2))
print(json.dumps(fx,indent=2));print('actual physical files',len(files))
