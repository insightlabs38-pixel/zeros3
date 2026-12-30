import datetime,hashlib,json,pathlib,sys
import laspy,numpy as np
root,out=map(pathlib.Path,sys.argv[1:3]);out.mkdir(exist_ok=True)
def sha(b):return hashlib.sha256(b).hexdigest()
src=root/'pdal/autzen_trim_7.las';p=laspy.read(src);p.points=p.points[:min(2048,len(p.points))]
prior=json.loads(pathlib.Path('studies/4215/out/result.json').read_text());assert sha(src.read_bytes())==next(x['sourceSHA'] for x in prior['rows'] if x['file']=='pdal/autzen_trim_7.las')
rows=[]
for minor in (4,5):
 d=laspy.convert(p,point_format_id=7,file_version=f'1.{minor}');d.header.creation_date=datetime.date(2024,1,1)
 # Remove inherited extra fields to make each actual producer layout explicit.
 names=list(d.point_format.extra_dimension_names)
 if names:d.remove_extra_dims(names)
 kinds=['u1','i1','u2','i2','u4','i4','u8','i8','f4','f8']
 specs=[(f'typed_{k}',k) for k in kinds]
 if minor==4:specs.extend([('vec_u16','3u2'),('vec_i8','2i1'),('raw7','7u1')])
 for name,k in specs:
  if name=='typed_i2':param=laspy.ExtraBytesParams(name,k,description='raw measured phase',scales=[0.125],offsets=[-5.0],no_data=[-32768])
  else:param=laspy.ExtraBytesParams(name,k,description='raw deterministic source-derived')
  d.add_extra_dim(param)
 n=len(d.points)
 # Raw struct assignment avoids scaled setter quantization.
 for j,(name,k) in enumerate(specs):
  a=d.points.array[name];dtype=a.dtype
  if dtype.kind=='f':
   a[:]=(np.asarray(d.X,dtype=np.float64)%(4096+j))/64-31.5
   if n>2:a[0]=-0.0;a[1]=0.0;a[2]=np.nextafter(dtype.type(0),dtype.type(1))
  else:
   vals=hashlib.shake_256(np.asarray(d.Y,dtype='<i4').tobytes()+name.encode()).digest(a.nbytes)
   a[:]=np.frombuffer(vals,dtype=dtype).reshape(a.shape)
   if name=='typed_i2' and n:a[0]=-32768
 bpath=out/f'extra-{minor}.las';d.write(bpath);b=bpath.read_bytes();q=laspy.read(bpath);assert q.points.array.tobytes()==d.points.array.tobytes()
 nv=int.from_bytes(b[100:104],'little');pos=int.from_bytes(b[94:96],'little');payload=[]
 for i in range(nv):
  z=int.from_bytes(b[pos+20:pos+22],'little')
  if b[pos+2:pos+18].rstrip(b'\0')==b'LASF_Spec' and int.from_bytes(b[pos+18:pos+20],'little')==4:payload.append(b[pos+54:pos+54+z])
  pos+=54+z
 assert len(payload)==1 and len(payload[0])==192*len(specs)
 fields=[];off=36
 for j,(name,k) in enumerate(specs):
  data=q.points.array[name];width=data.nbytes//n;r=payload[0][j*192:(j+1)*192];assert r[4:36].rstrip(b'\0').decode()==name
  start=int.from_bytes(b[96:100],'little');w=q.point_format.size
  raw=b''.join(b[start+i*w+off:start+i*w+off+width] for i in range(n));assert raw==data.tobytes();off+=width
  fields.append(dict(name=name,type=r[2],options=r[3],width=width,wireSHA=sha(raw),descriptorSHA=sha(r),descriptor=r.hex()))
 assert off==q.point_format.size
 if minor==5:assert all(1<=x['type']<=10 for x in fields)
 rows.append(dict(file=bpath.name,major=1,minor=minor,sourceSHA=sha(src.read_bytes()),rows=n,width=q.point_format.size,wireSHA=sha(b),wireBytes=len(b),rawSHA=sha(q.points.array.tobytes()),fields=fields))
print(json.dumps(rows,separators=(',',':')))
