"""Independent Btrfs superblock, system chunk bootstrap, DUP mirrors and trees."""
import pathlib,sys,json,struct,hashlib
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
for q in [dict(file='converted.btrfs',sourceSHA=json.load(open('studies/4641/out/result.json'))['images'][1]['sha'],nodeBytes=16384)]:
 p=root/q['file'];b=p.read_bytes();assert sha(b)==q['sourceSHA'];superb=b[65536:65536+4096];typ=u16(superb,196);checksum=digest(superb[32:],typ);assert superb[:len(checksum)]==checksum and superb[64:72]==b'_BHRfS_M' and u64(superb,48)==65536 and u64(superb,112)==len(b) and u64(superb,136)==1
 fsid=superb[32:48];generation=u64(superb,72);rootptr=u64(superb,80);chunkptr=u64(superb,88);node=u32(superb,148);sector=u32(superb,144);assert node==q['nodeBytes'] and sector==4096 and u64(superb,96)==0;devid=u64(superb,201);devuuid=superb[267:283];assert devid==1 and superb[283:299]==fsid;supers=[]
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
 fsNodes,fsItems=tree(roots[5]['logical'],5,roots[5]['level'],roots[5]['generation'])
 csNodes,csItems=tree(roots[7]['logical'],7,roots[7]['level'],roots[7]['generation']);csums={}
 for k,z in csItems:
  assert k[0]==(2**64-10) and k[1]==128 and len(z)%len(checksum)==0
  for j in range(0,len(z),len(checksum)):
   at=k[2]+j//len(checksum)*sector;assert at not in csums;csums[at]=z[j:j+len(checksum)]
 inodes={};runs={};names={}
 for k,z in fsItems:
  ino,kind,offset=k
  if kind==1:inodes[ino]=dict(size=u64(z,16),mode=u32(z,52),recordSHA=sha(z))
  if kind==96 and ino==roots[5]['dirid']:
   at=0
   while at<len(z):
    child,kt,ko=key(z,at);dn,nn=struct.unpack_from('<HH',z,at+25);end=at+30+dn+nn;assert nn>0 and end<=len(z);name=z[at+30:at+30+nn].decode()
    if kt==1:names[name]=child
    at=end
  if kind==108:runs.setdefault(ino,[]).append((offset,z))
 out=[];shared=set()
 for x in json.load(open('studies/4641/out/result.json'))['files']:
  ino=names[x['path'][1:]];size=inodes[ino]['size'];assert size==x['size'];value=bytearray(size);receipts=[];holes=0;at=0;read=0
  for logical,z in runs[ino]:
   ram=u64(z,8);comp=z[16];kind=z[20];assert comp==0 and logical>=at and logical<size;holes+=logical-at
   if kind==0:
    assert logical==0 and ram==size and len(z[21:])==size;value[:]=z[21:];at=size;receipts.append(dict(logical=0,bytes=size,inline=True,stored=len(z)-21,sha=sha(z[21:])));continue
   assert kind==1 and len(z)==53;disk,diskBytes,offset,n=struct.unpack_from('<QQQQ',z,21);take=min(n,size-logical);assert disk and diskBytes==ram and offset+n<=ram and disk%sector==0 and offset%sector==0
   cover=((take+sector-1)//sector)*sector;off=mapping(disk+offset,cover);raw=b[off[0]:off[0]+cover];assert all(b[p:p+cover]==raw for p in off);proofs=[]
   for j in range(0,cover,sector):
    addr=disk+offset+j;expected=csums[addr];part=raw[j:j+sector];assert digest(part,typ)==expected;proofs.append(dict(logical=addr,physical=off[0]+j,sha=sha(part),checksum=expected.hex()))
   value[logical:logical+take]=raw[:take];read+=cover*len(off);at=logical+take;shared.add((disk,diskBytes));receipts.append(dict(logical=logical,bytes=take,inline=False,disk=disk,diskBytes=diskBytes,extentOffset=offset,ramBytes=ram,selectedPhysical=off,selectedStoredBytes=cover,sha=sha(raw[:take]),sectorProofs=proofs))
  holes+=size-at;assert sha(value)==x['sha'];out.append(dict(path=x['path'],inode=ino,size=size,sha=sha(value),holeBytes=holes,physicalBytes=read,runs=receipts))
 wholeExtentBytes=sum(n for _,n in shared);actualSelected=sum(v['physicalBytes'] for v in out)
 rows.append(dict(file=q['file'],sourceSHA=q['sourceSHA'],rows=out,sharedPhysicalExtents=[dict(logical=d,bytes=n) for d,n in sorted(shared)],wholeExtentBytes=wholeExtentBytes,selectedPhysicalBytes=actualSelected,checksumSectors=len(csums),fsNodes=fsNodes,checksumNodes=csNodes))
print(json.dumps(dict(rows=rows),separators=(',',':')))
