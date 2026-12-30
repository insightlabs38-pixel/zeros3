"""Exact immutable-source virtual redup recipe and selected-range read economics."""
import pathlib,sys,struct,json,hashlib,zlib,bisect,random
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest();m=json.load(open('studies/4666/out/result.json'));rows=[]
for q in m['rows']:
 original=(root/q['file']).read_bytes();official=(root/(q['file'].removesuffix('.zsend')+'.redup')).read_bytes();assert sha(original)==q['sourceSHA'] and sha(official)==q['expandedSHA']
 refs={x['expandedRecord']:x for x in q['byrefs']};recipe=bytearray(b'ZRCP1'+bytes.fromhex(q['sourceSHA'])+bytes.fromhex(q['expandedSHA'])+struct.pack('<QQI',len(original),len(official),len(q['records'])));literal=bytearray();at=0
 for r in q['records']:
  origin=r['offset'];n=r['payloadBytes'];t=r['type']
  if t==6:a=refs[at];origin=a['sourceRecord'];n=a['sourcePayloadBytes']
  h=official[at:at+312];literal+=h+struct.pack('<QQ',origin+312,n)
  recipe+=struct.pack('<QQQB',r['offset'],origin,n,t)
  if t!=0:recipe+=h[280:312]
  if t==5:recipe+=h[8:40]
  at+=312+n
 assert at==len(official);b=bytes(recipe);pathlib.Path('studies/4671/fixtures/'+q['file']+'.zrcp').write_bytes(b)
 # Independent decoder reads serialized recipe only; external source/recipe hashes
 # checked once. Read counts model immutable ReaderAt source bytes, not disk IOPS.
 assert b[:5]==b'ZRCP1' and b[5:37]==bytes.fromhex(sha(original)) and b[37:69]==bytes.fromhex(sha(official))
 srcN,outN,count=struct.unpack_from('<QQI',b,69);assert srcN==len(original) and outN==len(official);p=89;entries=[];prefix=[];at=0
 for _ in range(count):
  off,origin,n,t=struct.unpack_from('<QQQB',b,p);p+=25;assert off+312<=srcN and origin+312+n<=srcN;ck=b[p:p+32] if t!=0 else b'';p+=len(ck);end=b[p:p+32] if t==5 else b'';p+=len(end);entries.append((off,origin,n,t,ck,end));prefix.append(at);at+=312+n
 assert p==len(b) and at==outN
 def header(e):
  off,origin,n,t,ck,end=e;h=bytearray(original[origin:origin+312]);read=312
  if t==0:vi=struct.unpack_from('<Q',h,16)[0];struct.pack_into('<Q',h,16,vi&~(3<<2))
  elif t==6:
   a=original[off:off+312];read+=312;obj,offset,_,guid=struct.unpack_from('<QQQQ',a,8);struct.pack_into('<Q',h,8,obj);struct.pack_into('<Q',h,24,offset);struct.pack_into('<Q',h,40,guid)
  elif t==5:h[8:40]=end
  if t!=0:h[280:312]=ck
  return bytes(h),read
 def read(at,n):
  assert 0<=at<=outN and 0<=n<=outN-at;out=bytearray();cost=0
  while n:
   i=bisect.bisect_right(prefix,at)-1;e=entries[i];off,origin,plen,t,ck,end=e;within=at-prefix[i]
   if within<312:
    h,c=header(e);take=min(n,312-within);out+=h[within:within+take];cost+=c
   else:
    rel=within-312;take=min(n,plen-rel);assert take>0;out+=original[origin+312+rel:origin+312+rel+take];cost+=take
   at+=take;n-=take
  return bytes(out),cost
 # actual full replay and scattered ranges, including boundaries and reference payloads
 full,cost=read(0,outN);assert full==official
 rng=random.Random(4671);queries=[]
 for _ in range(256):
  at=rng.randrange(outN);n=min(rng.choice((32,4096,16384)),outN-at);queries.append((at,n))
 for i in range(0,len(prefix),max(1,len(prefix)//64)):
  at=max(0,prefix[i]-7);queries.append((at,min(331,outN-at)))
 inputBytes=outputBytes=0;costs=[]
 for at,n in queries:
  v,c=read(at,n);assert v==official[at:at+n];inputBytes+=c;outputBytes+=n;costs.append(c)
 rows.append(dict(file=q['file'],sourceBytes=srcN,expandedBytes=outN,records=count,recipeBytes=len(b),recipeSHA=sha(b),recipeZlibBytes=len(zlib.compress(b,9)),literalDirectoryBytes=len(literal),literalZlibBytes=len(zlib.compress(literal,9)),fullLogicalSourceInput=cost,queries=len(queries),selectedInput=inputBytes,selectedOutput=outputBytes,maxSelectedInput=max(costs)))
print(json.dumps(dict(rows=rows),separators=(',',':')))
