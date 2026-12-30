import copy,hashlib,json,pathlib,struct,sys,datetime
import laspy,numpy as np
root,out=map(pathlib.Path,sys.argv[1:3]);out.mkdir(exist_ok=True)
source={x['file']:x for x in json.loads(pathlib.Path('studies/4215/out/result.json').read_text())['rows']}
def sha(b):return hashlib.sha256(b).hexdigest()
cases=[
 ('pdal/1.2-with-color.las','1.2',2),('pdal/1.2-with-color.las','1.3',5),('pdal/4_6.las','1.4',9),
 ('pdal/4_6.las','1.5',6),('pdal/autzen_trim_7.las','1.5',7),('laspy/append-bug.laz','1.5',8),('pdal/4_6.las','1.5',9),('laspy/fullwave.laz','1.5',10),
 ('laspy/1_4_w_evlr.las','1.5',6),
]
rows=[]
for i,(name,v,f) in enumerate(cases):
 p=root/name;assert sha(p.read_bytes())==source[name]['sourceSHA'];src=laspy.read(p,laz_backend=laspy.LazBackend.Lazrs)
 d=laspy.convert(src,point_format_id=f,file_version=v)
 d.points=d.points[:min(4096,len(d.points))]
 d.header.creation_date=datetime.date(2024,1,1)
 # Explicit deterministic subset, original integer coordinates and unchanged
 # applicable raw point fields; format conversion defines introduced fields.
 # New waveform columns (5/9) from non-waveform sources have zero values.
 if len(d.points)==0:raise ValueError('empty')
 raw=d.points.array.tobytes();xyz=np.stack((d.X,d.Y,d.Z),axis=-1).astype('<i4',copy=False).tobytes()
 for ext in ('.las','.laz') if v=='1.5' else ('.las',):
  dest=out/f'{i:02d}-{v}-f{f}{ext}';d.write(dest,laz_backend=laspy.LazBackend.Lazrs)
  b=dest.read_bytes();q=laspy.read(dest,laz_backend=laspy.LazBackend.Lazrs);assert q.points.array.tobytes()==raw
  assert np.stack((q.X,q.Y,q.Z),axis=-1).astype('<i4',copy=False).tobytes()==xyz
  hs,po,nv,flag,width=struct.unpack_from('<HIIBH',b,94)
  legacy=struct.unpack_from('<I',b,107)[0];extcnt=struct.unpack_from('<Q',b,247)[0] if int(v[-1])>=4 else 0
  assert b[:4]==b'LASF' and (flag&63)==f and width==q.point_format.size
  if v=='1.5':assert hs==393 and legacy==0 and extcnt==len(q.points)
  rows.append(dict(file=dest.name,source=name,sourceSHA=source[name]['sourceSHA'],version=v,format=f,compressed=ext=='.laz',pointOffset=po,header=hs,width=width,records=len(q.points),wireBytes=len(b),wireSHA=sha(b),rawSHA=sha(raw),rawBytes=len(raw),xyzSHA=sha(xyz),vlrs=nv,evlrs=len(q.header.evlrs or []),legacy=legacy,extended=extcnt,gpsHeader=b[375:393].hex() if v=='1.5' else ''))
print(json.dumps(dict(laspy=laspy.__version__,numpy=np.__version__,rows=rows),separators=(',',':')))
