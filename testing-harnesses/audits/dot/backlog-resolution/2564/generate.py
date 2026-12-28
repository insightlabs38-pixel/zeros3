import pathlib,json,hashlib,numpy as np,tensorstore as ts,struct,random
from scipy.io import netcdf_file
p=pathlib.Path(__file__).parent;d=pathlib.Path('/workspace/scratch/59970b1bf780/zs-n5-2564');d.mkdir(exist_ok=True)
sha=lambda b:hashlib.sha256(b).hexdigest()
air=pathlib.Path('/tmp/zs-resume/studies/2093/air_temperature.nc');assert sha(air.read_bytes())=='c606b89c35970a2983b914b76df4adbb409003ef34aa7cfd7f582e41f307482b'
with netcdf_file(air,'r',mmap=False) as f:a=np.ascontiguousarray(f.variables['air'].data,dtype='<i2')
sift=pathlib.Path('/tmp/zs-resume/studies/2337/fixtures/base.bin').read_bytes();assert sha(sift)=='14a29b145a50cd62bf2b184d88dc7180604dadbb0208fb183ea0e2bf7654ad72'
b=np.frombuffer(sift,dtype='<f4').reshape(-1,128)
x=a.ravel()[:4096]
rows=[]
def pack(name,arr,ch,codec):
 path=d/name
 spec=dict(driver='n5',kvstore=dict(driver='file',path=str(path)+'/'))
 q=ts.open(dict(**spec,metadata=dict(dimensions=list(arr.shape),blockSize=list(ch),dataType=str(arr.dtype),compression=codec),create=True,delete_existing=True)).result();q.write(arr).result()
 r=ts.open(spec).result();actual=r.read().result();assert np.array_equal(actual,arr,equal_nan=True)
 files={}
 for f in sorted(path.rglob('*')):
  if f.is_file():
   z=f.read_bytes();files[f.relative_to(path).as_posix()]=dict(sha=sha(z),bytes=len(z))
 qs=[];shape=arr.shape
 for kind,sel in [('full',tuple(slice(0,n)for n in shape)),('point',tuple(slice(n//2,n//2+1)for n in shape)),('edge',tuple(slice(max(0,n-3),n)for n in shape)),('step',tuple(slice(0,n,3)for n in shape))]:
  ans=r[sel].read().result();assert np.array_equal(ans,arr[sel],equal_nan=True);qs.append(dict(kind=kind,region=','.join(f'{x.start}:{x.stop}:{x.step or 1}'for x in sel),sha=sha(np.ascontiguousarray(ans).tobytes()),shape=list(ans.shape)))
 print(name,arr.shape,arr.dtype,'files',len(files),'bytes',sum(z['bytes']for z in files.values()))
 rows.append(dict(name=name,stage=0,path=str(path),files=files,queries=qs,shape=list(shape),dtype=str(arr.dtype)))
for dt in ['int8','uint8','int16','uint16','int32','uint32','int64','uint64','float32','float64']:
 v=(x.astype(np.int64)*65537 if dt.endswith('64') and 'float' not in dt else x).astype(dt)
 if dt=='float64':v=(b.ravel()[:4096].astype(dt)/7)
 if dt=='float32':v=b.ravel()[:4096].copy()
 pack(dt,v.reshape(16,8,32),(9,5,17),dict(type='raw' if 'int' in dt else 'gzip',**({} if 'int'in dt else {'level':3})))
pack('rank1',x,(997,),dict(type='zstd',level=3))
pack('rank8',x.reshape(2,2,2,2,4,4,4,4),(1,2,1,2,3,4,2,3),dict(type='raw'))
# Actual NetCDF large raw blocks; use a bounded slice rather than replicate source.
a=a[:min(128,a.shape[0])]
pack('large-raw',a,(min(64,a.shape[0]),a.shape[1],a.shape[2]),dict(type='raw'))
(p/'fixtures.json').write_text(json.dumps(rows,indent=1)+'\n')
print('actual stages',len(rows),'queries',sum(len(r['queries'])for r in rows))
