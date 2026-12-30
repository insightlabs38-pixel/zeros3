"""Independent full wire expansion receipt; source payloads remain opaque."""
import pathlib,sys,struct,hashlib,json
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest();mask=(1<<64)-1;rows=[]
for q in json.load(open('studies/4666/out/result.json'))['rows']:
 z=(root/q['file']).read_bytes();official=(root/(q['file'].removesuffix('.zsend')+'.redup')).read_bytes();assert sha(z)==q['sourceSHA'] and sha(official)==q['expandedSHA'];assert q['endian']=='<'
 state=(0,0,0,0);out=bytearray();refs={a['expandedRecord']:a for a in q['byrefs']};records={r['offset']:r for r in q['records']};receipts=[]
 def add(p):
  global state
  a,b,c,d=state
  for (x,) in struct.iter_unpack('<I',p):a=(a+x)&mask;b=(b+a)&mask;c=(c+b)&mask;d=(d+c)&mask
  state=a,b,c,d
 for v in q['records']:
  h=bytearray(z[v['offset']:v['offset']+312]);p=z[v['payloadOffset']:v['payloadOffset']+v['payloadBytes']];target=len(out);typ=v['type']
  if typ==0:
   state=(0,0,0,0);vi=struct.unpack_from('<Q',h,16)[0];struct.pack_into('<Q',h,16,vi&~(3<<2))
  elif typ==6:
   a=refs[target];source=records[a['sourceRecord']];h=bytearray(z[source['offset']:source['offset']+312]);assert struct.unpack_from('<I',h)[0]==3
   guid,obj,off=a['target'];struct.pack_into('<Q',h,8,obj);struct.pack_into('<Q',h,24,off);struct.pack_into('<Q',h,40,guid);p=z[a['sourcePayloadOffset']:a['sourcePayloadOffset']+a['sourcePayloadBytes']];assert sha(p)==a['sourcePayloadSHA']
  elif typ==5:
   if any(struct.unpack_from('<QQQQ',h,8)):struct.pack_into('<QQQQ',h,8,*state)
  if typ!=0:h[280:]=bytes(32)
  add(h[:280])
  if typ!=0:struct.pack_into('<QQQQ',h,280,*state)
  add(h[280:]);add(p);out+=h+p
  receipts.append(dict(originalOffset=v['offset'],expandedOffset=target,headerSHA=sha(h),payloadSHA=sha(p),payloadBytes=len(p)))
  if typ==5:state=(0,0,0,0)
 assert out==official
 rows.append(dict(file=q['file'],sourceSHA=q['sourceSHA'],expandedSHA=sha(out),expandedBytes=len(out),originalBytes=len(z),records=receipts))
print(json.dumps(dict(rows=rows),separators=(',',':')))
