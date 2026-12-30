import hashlib,json,pathlib,random,sys
import laspy,numpy as np
roots=list(map(pathlib.Path,sys.argv[1:3]));fs=json.loads(pathlib.Path('studies/4223/out/result.json').read_text())
def sha(b):return hashlib.sha256(b).hexdigest()
def schema(f,width):
 a=[]
 def add(n,o,w,k):a.append(dict(name=n,offset=o,width=w,kind=k,mask=0,shift=0))
 def bits(n,o,m,s):a.append(dict(name=n,offset=o,width=1,kind='bits',mask=m,shift=s))
 for i,n in enumerate(('X','Y','Z')):add(n,i*4,4,'signed')
 add('intensity',12,2,'unsigned')
 if f<=5:
  bits('return_number',14,7,0);bits('number_of_returns',14,56,3);bits('scan_direction_flag',14,64,6);bits('edge_of_flight_line',14,128,7)
  bits('classification',15,31,0);bits('synthetic',15,32,5);bits('key_point',15,64,6);bits('withheld',15,128,7);add('scan_angle_rank',16,1,'signed');add('user_data',17,1,'unsigned');add('point_source_id',18,2,'unsigned')
  if f in (1,3,4,5):add('gps_time',20,8,'float_bits')
  if f in (2,3,5):
   c=20 if f==2 else 28
   for j,n in enumerate(('red','green','blue')):add(n,c+2*j,2,'unsigned')
  if f in (4,5):wave=28 if f==4 else 34
  else:wave=None
 else:
  bits('return_number',14,15,0);bits('number_of_returns',14,240,4)
  for j,n in enumerate(('synthetic','key_point','withheld','overlap')):bits(n,15,1<<j,j)
  bits('scanner_channel',15,48,4);bits('scan_direction_flag',15,64,6);bits('edge_of_flight_line',15,128,7)
  add('classification',16,1,'unsigned');add('user_data',17,1,'unsigned');add('scan_angle',18,2,'signed');add('point_source_id',20,2,'unsigned');add('gps_time',22,8,'float_bits')
  if f in (7,8,10):
   for j,n in enumerate(('red','green','blue')):add(n,30+2*j,2,'unsigned')
  if f in (8,10):add('nir',36,2,'unsigned')
  wave=30 if f==9 else 38 if f==10 else None
 if wave is not None:
  add('wavepacket_index',wave,1,'unsigned');add('wavepacket_offset',wave+1,8,'unsigned');add('wavepacket_size',wave+9,4,'unsigned')
  for j,n in enumerate(('return_point_wave_location','x_t','y_t','z_t')):add(n,wave+13+j*4,4,'float_bits')
 end=max(x['offset']+x['width'] for x in a);assert end<=width
 if width>end:add('extra_raw',end,width-end,'opaque')
 return a
out=[]
for f in fs:
 root=roots[int(f['derived'])];p=root/f['file'];raw=p.read_bytes();assert sha(raw)==f['sourceSHA'];d=laspy.read(p,laz_backend=laspy.LazBackend.Lazrs)
 width,n=f['width'],f['rows'];off=d.header.offset_to_point_data;fmt=d.point_format.id;assert d.header.point_count==n and d.point_format.size==width and d.points.array.tobytes()==raw[off:off+n*width]
 desc=schema(fmt,width);allnames=set(d.point_format.standard_dimension_names);assert allnames=={x['name'] for x in desc if x['name']!='extra_raw'},(fmt,allnames,desc)
 rng=random.Random(4230);ords=sorted(set([0,n-1,n//2]+[rng.randrange(n) for _ in range(64)])) if n else []
 for q in desc:
  name=q['name'];w=q['width'];selected=[]
  for i in ords:
   p=raw[off+i*width+q['offset']:off+i*width+q['offset']+w]
   if q['mask']:p=bytes([(p[0]&q['mask'])>>q['shift']])
   selected.append(p)
  actual=b''.join(selected)
  if name!='extra_raw':
   a=np.asarray(d.points[name])[ords]
   dtype=('<f' if q['kind']=='float_bits' else '<i' if q['kind']=='signed' else '<u')+str(w);expected=a.astype(np.dtype(dtype),copy=False).tobytes()
   assert actual==expected,(f['file'],name,w,sha(actual),sha(expected))
  q['selectedBytes']=len(actual);q['selectedSHA']=sha(actual)
 out.append(dict(file=f['file'],derived=f['derived'],sourceSHA=f['sourceSHA'],size=f['size'],format=fmt,width=width,rows=n,ordinals=ords,fields=desc))
print(json.dumps(out,separators=(',',':')))
