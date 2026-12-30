import hashlib,json,pathlib,sys
import laspy,numpy as np
roots=list(map(pathlib.Path,sys.argv[1:3]));files=json.loads(pathlib.Path('studies/4230/out/result.json').read_text())
def sha(b):return hashlib.sha256(b).hexdigest()
widths=[0,1,1,2,2,4,4,8,8,4,8]
def descriptors(v,minor,remaining):
 if len(v)%192:raise ValueError('descriptor size')
 out=[];offset=0
 for i in range(0,len(v),192):
  d=v[i:i+192];t,opts=d[2:4];name=d[4:36].rstrip(b'\0')
  if t==0:n,w=opts,1;kind='opaque'
  elif 1<=t<=10:n,w=1,widths[t];kind='scalar'
  elif 11<=t<=30 and minor<5:n,w=(t-1)//10+1,widths[(t-1)%10+1];kind='legacy-array'
  else:raise ValueError('reserved/deprecated type')
  if n==0 or offset+n*w>remaining:raise ValueError('extra bytes extent')
  out.append(dict(index=i//192,offset=offset,width=n*w,elementWidth=w,count=n,type=t,options=opts,name=name.hex(),kind=kind,rawSHA=sha(d),noData=d[40:64].hex(),minimum=d[64:88].hex(),maximum=d[88:112].hex(),scale=d[112:136].hex(),translation=d[136:160].hex()))
  offset+=n*w
 if offset<remaining:out.append(dict(index=-1,offset=offset,width=remaining-offset,kind='undocumented-tail'))
 return out
out=[]
for f in files:
 extra=next((x for x in f['fields'] if x['name']=='extra_raw'),None)
 if not extra:continue
 p=roots[int(f['derived'])]/f['file'];raw=p.read_bytes();assert sha(raw)==f['sourceSHA']
 d=laspy.read(p);off=d.header.offset_to_point_data;w=f['width'];a=extra['offset'];minor=d.header.version.minor
 # Read raw VLR payload directly, not a library reserialization.
 nh=int.from_bytes(raw[94:96],'little');nv=int.from_bytes(raw[100:104],'little')
 payloads=[];pos=nh
 for _ in range(nv):
  assert pos+54<=off
  user=raw[pos+2:pos+18].rstrip(b'\0');ident=int.from_bytes(raw[pos+18:pos+20],'little');n=int.from_bytes(raw[pos+20:pos+22],'little')
  assert pos+54+n<=off
  if user==b'LASF_Spec' and ident==4:payloads.append(raw[pos+54:pos+54+n])
  pos+=54+n
 assert len(payloads)<=1
 desc=descriptors(payloads[0] if payloads else b'',minor,extra['width'])
 names=list(d.point_format.extra_dimension_names);ordinals=f['ordinals']
 assert len(desc)==len(names),(f['file'],desc,names)
 reports=[]
 for q,name in zip(desc,names):
  o=a+q['offset'];n=q['width'];a1=b''.join(raw[off+i*w+o:off+i*w+o+n] for i in ordinals)
  independent=d.points.array[name][ordinals].tobytes()
  assert a1==independent,(f['file'],name,q)
  if q['index']>=0:assert bytes.fromhex(q['name']).decode()==name
  q['oracleName']=name;q['selectedSHA']=sha(a1);q['selectedBytes']=len(a1)
  reports.append(q)
 assert sum(x['width'] for x in reports)==extra['width']
 out.append(dict(file=f['file'],sourceSHA=f['sourceSHA'],derived=f['derived'],minor=minor,baseWidth=a,extraWidth=extra['width'],pointCount=f['rows'],ordinalCount=len(ordinals),descriptors=reports))
# Closed type/geometry cases independent of original corpus.
def make(t,o):return bytes([0,0,t,o])+bytes(188)
for raw,minor,width in [(make(31,0),4,1),(make(23,0),5,6),(make(0,0),4,9),(make(8,0),4,7),(make(3,0)+b'x',4,4)]:
 try:descriptors(raw,minor,width)
 except ValueError:continue
 raise AssertionError('invalid descriptor accepted')
print(json.dumps(out,separators=(',',':')))
