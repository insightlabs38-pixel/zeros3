"""Independent actual OpenZFS send/redup records, Fletcher4 and byref data proof."""
import pathlib,sys,struct,json,hashlib,collections
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest();mask=(1<<64)-1;magic=0x2f5bacbac
def parse(z):
 endian='<' if struct.unpack_from('<Q',z,8)[0]==magic else '>';assert struct.unpack_from(endian+'Q',z,8)[0]==magic
 u=lambda b,o:struct.unpack_from(endian+'Q',b,o)[0];i=lambda b,o:struct.unpack_from(endian+'I',b,o)[0]
 def ck(a,p):
  assert len(p)%4==0
  x,y,w,v=a
  for (q,) in struct.iter_unpack(endian+'I',p):
   x=(x+q)&mask;y=(y+x)&mask;w=(w+y)&mask;v=(v+w)&mask
  return x,y,w,v
 at=0;state=(0,0,0,0);out=[];counts=collections.Counter()
 while at<len(z):
  h=z[at:at+312];assert len(h)==312;t,declared=struct.unpack_from(endian+'II',h);assert t in (0,1,2,3,4,5,6,7,8,9,10);pre=state;state=ck(state,h[:280]);stored=struct.unpack_from(endian+'QQQQ',h,280)
  if t!=0 and any(stored):assert stored==state,(at,t,'record checksum')
  state=ck(state,h[280:]);n=0
  r=dict(type=t,offset=at,headerSHA=sha(h),declared=declared,recordChecksumPresent=t!=0 and any(stored))
  if t==0:
   assert u(h,8)==magic;n=declared;vi=u(h,16);r.update(hdrtype=vi&3,features=(vi>>2)&((1<<56)-1),toguid=u(h,40),fromguid=u(h,48),toname=h[56:312].split(b'\0')[0].decode())
  elif t==1:n=i(h,36) or ((i(h,28)+7)//8*8);r.update(object=u(h,8),toguid=u(h,40))
  elif t==3:
   n=u(h,96) if h[50]!=0 else u(h,32);r.update(object=u(h,8),offsetFile=u(h,24),logical=u(h,32),toguid=u(h,40),checksumType=h[48],flags=h[49],compression=h[50],keySHA=sha(h[56:96]),compressedSize=u(h,96),crypto=h[104:140].hex())
  elif t==6:r.update(object=u(h,8),offsetFile=u(h,16),logical=u(h,24),toguid=u(h,32),refguid=u(h,40),refobject=u(h,48),refoffset=u(h,56),checksumType=h[64],flags=h[65],keySHA=sha(h[72:112]))
  elif t==5:assert struct.unpack_from(endian+'QQQQ',h,8)==pre,(at,'end checksum');r.update(endChecksum=list(pre),toguid=u(h,40))
  elif t==7:n=u(h,40) or u(h,16)
  elif t==8:n=(i(h,52)+7)//8*8
  end=at+312+n;assert end<=len(z) and n%4==0,(at,t,n);p=z[at+312:end];state=ck(state,p);r.update(payloadOffset=at+312,payloadBytes=n,payloadSHA=sha(p));out.append(r);counts[t]+=1
  if t==5:state=(0,0,0,0)
  at=end
 assert at==len(z) and state==(0,0,0,0);return out,endian,dict(counts)
rows=[]
for q in json.load(open('studies/4662/out/acquire.txt')):
 base=q['file'].removesuffix('.zsend');wire=(root/q['file']).read_bytes();expanded=(root/(base+'.redup')).read_bytes();assert sha(wire)==q['sourceSHA'];records,endian,counts=parse(wire);refRecords,e2,c2=parse(expanded);assert endian==e2 and len(records)==len(refRecords);known={};byrefs=[];direct=0;resolved=0
 for a,b in zip(records,refRecords):
  if a['type']==3:
   key=(a['toguid'],a['object'],a['offsetFile']);known[key]=a;direct+=a['payloadBytes'];assert b['type']==3 and all(a[k]==b[k] for k in ('object','offsetFile','logical','toguid','payloadSHA','payloadBytes','crypto','compression','checksumType','keySHA'))
  elif a['type']==6:
   key=(a['refguid'],a['refobject'],a['refoffset']);target=(a['toguid'],a['object'],a['offsetFile']);v=known[key]
   assert b['type']==3 and (b['toguid'],b['object'],b['offsetFile'])==target and b['logical']==a['logical']==v['logical'] and b['payloadSHA']==v['payloadSHA'] and b['payloadBytes']==v['payloadBytes'] and b['crypto']==v['crypto'] and b['compression']==v['compression']
   byrefs.append(dict(target=target,source=key,logical=a['logical'],sourceRecord=v['offset'],sourcePayloadOffset=v['payloadOffset'],sourcePayloadBytes=v['payloadBytes'],sourcePayloadSHA=v['payloadSHA'],crypto=v['crypto'],expandedRecord=b['offset']));known[target]=v;resolved+=v['payloadBytes']
  else:assert a['type']==b['type'] and a['payloadSHA']==b['payloadSHA'] and a['payloadBytes']==b['payloadBytes']
 rows.append(dict(file=q['file'],sourceSHA=sha(wire),sourceBytes=len(wire),expandedSHA=sha(expanded),expandedBytes=len(expanded),endian=endian,counts=counts,expandedCounts=c2,directPayloadBytes=direct,byrefPayloadBytes=resolved,records=records,byrefs=byrefs))
print(json.dumps(dict(rows=rows),separators=(',',':')))
