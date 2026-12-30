"""Independent Btrfs superblock, system chunk bootstrap, DUP mirrors and trees."""
import pathlib,sys,json,struct,hashlib,zstandard
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest();u16=lambda z,p:struct.unpack_from('<H',z,p)[0];u32=lambda z,p:struct.unpack_from('<I',z,p)[0];u64=lambda z,p:struct.unpack_from('<Q',z,p)[0]
table=[]
for i in range(256):
 c=i
 for _ in range(8):c=(c>>1)^((-(c&1))&0x82f63b78)
 table.append(c)
def crcraw(b,seed=0xffffffff):
 c=seed
 for x in b:c=table[(c^x)&255]^(c>>8)
 return c
def digest(z,typ):
 if typ==0:return struct.pack('<I',crcraw(z)^0xffffffff)
 if typ==2:return hashlib.sha256(z).digest()
 raise ValueError(typ)
def key(z,p=0):return u64(z,p),z[p+8],u64(z,p+9)
rows=[]
for q in [json.load(open('studies/4636/out/result.json'))]:
 p=root/q['file'];b=p.read_bytes();assert sha(b)==q['sourceSHA'];superb=b[65536:65536+4096];typ=u16(superb,196);checksum=digest(superb[32:],typ);assert superb[:len(checksum)]==checksum and superb[64:72]==b'_BHRfS_M' and u64(superb,48)==65536 and u64(superb,112)==len(b) and u64(superb,136)==1
 fsid=superb[32:48];generation=u64(superb,72);rootptr=u64(superb,80);chunkptr=u64(superb,88);node=u32(superb,148);sector=u32(superb,144);assert node==16384 and sector==4096 and u64(superb,96)==0;devid=u64(superb,201);devuuid=superb[267:283];assert devid==1 and superb[283:299]==fsid;supers=[]
 for n in (65536,64<<20):
  z=b[n:n+4096];c=digest(z[32:],typ);assert z[:len(c)]==c and z[32:48]==fsid and u64(z,48)==n and u64(z,72)==generation and u64(z,80)==rootptr and u64(z,88)==chunkptr;supers.append(dict(offset=n,sha=sha(z),generation=generation))
 def chunk(k,z):
  assert k[:2]==(256,228) and len(z)>=80;length,owner,stripe,flags=struct.unpack_from('<QQQQ',z);ioalign,iowidth,sectorbytes,ns,sub=struct.unpack_from('<IIIHH',z,32);assert len(z)==48+32*ns and length>0 and stripe>0 and ns in (1,2) and sectorbytes==sector;phys=[]
  for j in range(ns):
   a=48+j*32;dev,off=struct.unpack_from('<QQ',z,a);assert dev==devid and z[a+16:a+32]==devuuid and off+length<=len(b);phys.append(off)
  assert (ns==1 and not flags&~7) or (ns==2 and flags&32 and not flags&~39)
  return dict(logical=k[2],bytes=length,type=flags,stripeBytes=stripe,physical=phys,sha=sha(z))
 n=u32(superb,160);raw=superb[811:811+n];chunks=[];at=0
 while at<len(raw):
  k=key(raw,at);ns=u16(raw,at+17+44);end=at+17+48+32*ns;assert end<=len(raw);chunks.append(chunk(k,raw[at+17:end]));at=end
 assert at==n;bootstrap=list(chunks)
 def mapping(logical,n):
  c=next(v for v in chunks if v['logical']<=logical and logical+n<=v['logical']+v['bytes']);return [off+logical-c['logical'] for off in c['physical']]
 def tree(logical,owner,level,gen):
  seen=set();nodes=[];items=[]
  def walk(logical,level,gen):
   assert logical not in seen;seen.add(logical);offs=mapping(logical,node);copies=[b[o:o+node] for o in offs];z=copies[0];assert all(v==z for v in copies)
   c=digest(z[32:],typ);assert z[:len(c)]==c and z[32:48]==fsid and u64(z,48)==logical and u64(z,80)==gen and u64(z,88)==owner and z[100]==level;count=u32(z,96);nodes.append(dict(logical=logical,physical=offs,generation=gen,owner=owner,level=level,items=count,sha=sha(z)));prev=None
   if level:
    assert 101+33*count<=node;first=None
    for i in range(count):
     a=101+33*i;k=key(z,a);assert prev is None or k>prev;prev=k
     if first is None:first=k
     actual=walk(u64(z,a+17),level-1,u64(z,a+25));assert actual==k
    return first
   assert 101+25*count<=node;spans=[];first=None
   for i in range(count):
    a=101+25*i;k=key(z,a);assert prev is None or k>prev;prev=k
    if first is None:first=k
    off,n=struct.unpack_from('<II',z,a+17);lo=101+off;assert lo>=101+25*count and lo+n<=node;spans.append((lo,lo+n));items.append((k,z[lo:lo+n]))
   assert all(x[1]<=y[0] for x,y in zip(sorted(spans),sorted(spans)[1:]));return first
  walk(logical,level,gen);assert all(a[0]<c[0] for a,c in zip(items,items[1:]));return nodes,items
 chunkNodes,chunkItems=tree(chunkptr,3,superb[199],u64(superb,164));chunks=[chunk(k,z) for k,z in chunkItems if k[1]==228];assert all(c in chunks for c in bootstrap);assert all(a['logical']+a['bytes']<=c['logical'] for a,c in zip(chunks,chunks[1:]))
 rootsNodes,rootItems=tree(rootptr,1,superb[198],generation);roots={}
 for k,z in rootItems:
  if k[1]==132:
   assert len(z)>=239;roots[k[0]]=dict(objectid=k[0],generation=u64(z,160),dirid=u64(z,168),logical=u64(z,176),refs=u32(z,216),level=z[238],sha=sha(z))
 rootsLive=(5,256,257,258);rootRecords={};forward={};backward={};default=None
 for k,z in rootItems:
  if k[1]==132 and k[0] in rootsLive:
   assert k[2]==0 and len(z)>=439;rootRecords[k[0]]=dict(root=roots[k[0]],flags=u64(z,208),uuid=z[247:263].hex(),parentUUID=z[263:279].hex(),receivedUUID=z[279:295].hex(),lastSnapshot=u64(z,200))
  if k[1] in (144,156):
   assert len(z)>=18;d,seq,n=struct.unpack_from('<QQH',z);assert n and len(z)==18+n;name=z[18:];parent,child=(k[0],k[2]) if k[1]==156 else (k[2],k[0]);record=dict(parent=parent,child=child,dirid=d,sequence=seq,name=name.decode(),sha=sha(z))
   refsTable=forward if k[1]==156 else backward;assert (parent,child) not in refsTable;refsTable[parent,child]=record
  if k[:2]==(6,84):
   target,kt,ko=key(z);dn,nn=struct.unpack_from('<HH',z,25);assert nn==7 and dn==0 and z[30:]==b'default' and kt==132 and ko==0 and k[2]==crcraw(b'default',0xfffffffe);default=target
 assert forward==backward and set(forward)=={(5,256),(256,257),(5,258)} and default==258
 assert rootRecords[5]['flags']==0 and rootRecords[256]['flags']==0 and rootRecords[257]['flags']==1 and rootRecords[258]['flags']==1
 assert len({v['uuid'] for v in rootRecords.values()})==4 and all(v['parentUUID']=='00'*16 and v['receivedUUID']=='00'*16 and v['lastSnapshot']==0 for v in rootRecords.values())
 trees=[];namespace=[];fs={}
 for owner in (*rootsLive,7):
  r=roots[owner];assert r['refs']>0;nodes,items=tree(r['logical'],owner,r['level'],r['generation']);trees.append(dict(root=r,nodes=nodes,items=[dict(key=k,sha=sha(z),bytes=len(z)) for k,z in items]));fs[owner]=items
 for (parent,child),ref in forward.items():
  records=[]
  for k,z in fs[parent]:
   if k[0]!=ref['dirid'] or k[1] not in (84,96):continue
   at=0
   while at<len(z):
    target,kt,ko=key(z,at);dn,nn=struct.unpack_from('<HH',z,at+25);typ2=z[at+29];end=at+30+nn+dn;assert nn>0 and end<=len(z);name=z[at+30:at+30+nn].decode()
    if target==child and kt==132:
     assert ko==0 and dn==0 and typ2==2 and name==ref['name'];assert k[2]==(ref['sequence'] if k[1]==96 else crcraw(name.encode(),0xfffffffe));records.append(dict(key=k,sha=sha(z[at:end])))
    at=end
  assert {x['key'][1] for x in records}=={84,96} and len(records)==2;namespace.append(dict(ref=ref,records=records))
 csums={}
 for k,z in fs[7]:
  assert k[0]==2**64-10 and k[1]==128 and len(z)%len(checksum)==0
  for j in range(0,len(z),len(checksum)):
   at=k[2]+j//len(checksum)*sector;assert at not in csums;csums[at]=z[j:j+len(checksum)]
 expected={x['path']:x for x in q['files']};prefix={5:'',256:'/alpha',257:'/alpha/nested',258:'/beta'};dataRows=[];refsByName={}
 for owner in rootsLive:
  items=fs[owner];inodes={};ears={};runs={}
  for k,z in items:
   ino,kind,offset=k
   if kind==1:inodes[ino]=dict(inode=ino,size=u64(z,16),mode=u32(z,52),sha=sha(z))
   if kind==96:
    at=0
    while at<len(z):
     child,kt,ko=key(z,at);dn,nn=struct.unpack_from('<HH',z,at+25);end=at+30+dn+nn;assert nn and end<=len(z);name=z[at+30:at+30+nn].decode()
     if kt==1:assert dn==0 and ko==0;ears.setdefault(ino,[]).append((name,child))
     elif kt==132:assert (owner,child) in forward and forward[owner,child]['name']==name
     else:raise ValueError(kt)
     at=end
   if kind==108:runs.setdefault(ino,[]).append((offset,z))
  def decode(codec,raw,n):
   if codec==0:assert len(raw)>=n;return raw[:n]
   assert codec==3;d=zstandard.ZstdDecompressor().decompressobj();z=d.decompress(raw)+d.flush();assert d.eof and not any(d.unused_data) and len(z)==n;return z
  def walk(ino,path):
   v=inodes[ino]
   if v['mode']&0xf000==0x4000:
    for name,child in ears.get(ino,[]):walk(child,path.rstrip('/')+'/'+name)
    return
   assert v['mode']&0xf000==0x8000 and path in expected;size=v['size'];out=bytearray(size);proofs=[];at=0
   for logical,z in runs.get(ino,[]):
    assert logical>=at and logical<size and len(z)>=21;ram=u64(z,8);codec=z[16];kind=z[20];assert z[17:20]==bytes(3)
    if kind==0:
     data=decode(codec,z[21:],ram);assert logical==0 and len(data)==size;out[:]=data;at=size;proofs.append(dict(logical=0,inline=True,bytes=size,codec=codec,sha=sha(data)));continue
    assert kind==1 and len(z)==53;disk,diskBytes,offset,n=struct.unpack_from('<QQQQ',z,21);take=min(n,size-logical);assert disk and offset+n<=ram
    offsets=mapping(disk,diskBytes);raw=b[offsets[0]:offsets[0]+diskBytes];assert all(b[p:p+diskBytes]==raw for p in offsets);sectors=[]
    for j in range(0,diskBytes,sector):
     part=raw[j:j+sector];cs=csums[disk+j];assert digest(part,typ)==cs;sectors.append(sha(part))
    decoded=decode(codec,raw,ram);data=decoded[offset:offset+take];assert len(data)==take;out[logical:logical+take]=data;at=logical+take;proofs.append(dict(logical=logical,inline=False,bytes=take,codec=codec,sha=sha(data),physical=offsets,sectorSHA=sectors))
   assert size==expected[path]['size'] and sha(out)==expected[path]['sha'];dataRows.append(dict(root=owner,inode=ino,path=path,size=size,sha=sha(out),inodeSHA=v['sha'],runs=proofs));refsByName.setdefault(ino,[]).append((owner,path))
  walk(roots[owner]['dirid'],prefix[owner] or '/')
 assert set(x['path'] for x in dataRows)==set(expected)
 collisions=[dict(inode=ino,paths=v) for ino,v in refsByName.items() if len(v)>1];assert collisions
 rows.append(dict(file=q['file'],sourceSHA=q['sourceSHA'],dataRows=dataRows,inodeCollisions=collisions))
print(json.dumps(dict(rows=rows),separators=(',',':')))
