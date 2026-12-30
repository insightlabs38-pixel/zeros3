"""Independent Btrfs superblock, system chunk bootstrap, DUP mirrors and trees."""
import pathlib,sys,json,struct,hashlib,zlib,zstandard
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
for q in json.load(open('studies/4630/out/result.json'))['rows']:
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
 trees=[];rawTrees={}
 for owner in (5,7):
  r=roots[owner];assert r['refs']>0;nodes,items=tree(r['logical'],owner,r['level'],r['generation']);rawTrees[owner]=items
 fs=rawTrees[5];cs=rawTrees[7];csums={}
 for k,z in cs:
  assert k[1]==128 and len(z)%len(checksum)==0
  for j in range(0,len(z),len(checksum)):
   at=k[2]+j//len(checksum)*sector;assert at not in csums;csums[at]=z[j:j+len(checksum)]
 inodes={};dirs={};dirhashes={};refs={};extents={};xattrs={}
 for k,z in fs:
  ino,kind,offset=k
  if kind==1:
   assert len(z)>=160 and ino not in inodes;inodes[ino]=dict(inode=ino,size=u64(z,16),nbytes=u64(z,24),links=u32(z,40),uid=u32(z,44),gid=u32(z,48),mode=u32(z,52),flags=u64(z,64),recordSHA=sha(z),mtimeSec=struct.unpack_from('<q',z,136)[0],mtimeNsec=u32(z,144))
  elif kind==12:
   at=0
   while at<len(z):
    index,n=struct.unpack_from('<QH',z,at);assert n>0 and at+10+n<=len(z);name=z[at+10:at+10+n].decode();refs.setdefault(ino,[]).append(dict(parent=offset,index=index,name=name));at+=10+n
  elif kind in (24,84,96):
   at=0
   while at<len(z):
    target,kt,ko=key(z,at);dn,nn=struct.unpack_from('<HH',z,at+25);typ2=z[at+29];end=at+30+nn+dn;assert nn>0 and end<=len(z);name=z[at+30:at+30+nn].decode();data=z[at+30+nn:end]
    if kind==24:xattrs.setdefault(ino,[]).append(dict(name=name,size=dn,sha=sha(data)))
    else:
     assert kt==1 and ko==0 and dn==0
     ent=dict(parent=ino,child=target,name=name,type=typ2)
     if kind==96:dirs.setdefault(ino,[]).append(ent|dict(index=offset))
     else:assert crcraw(name.encode(),0xfffffffe)==offset;dirhashes.setdefault(ino,[]).append(ent)
    at=end
  elif kind==108:
   extents.setdefault(ino,[]).append((offset,z))
 for parent,v in dirs.items():
  assert sorted((e['name'],e['child'],e['type']) for e in v)==sorted((e['name'],e['child'],e['type']) for e in dirhashes[parent])
  for x in v:
   assert dict(parent=parent,index=x['index'],name=x['name']) in refs[x['child']]
 def decode(comp,z,n):
  if comp==0:assert len(z)>=n;return z[:n]
  if comp==1:
   d=zlib.decompressobj();out=d.decompress(z)+d.flush();assert d.eof and not any(d.unused_data) and not d.unconsumed_tail
  elif comp==3:
   d=zstandard.ZstdDecompressor().decompressobj();out=d.decompress(z)+d.flush();assert d.eof and not any(d.unused_data)
  else:raise ValueError(comp)
  assert len(out)==n;return out
 values={};totalStored=0;totalHoles=0;sectorProofs=0
 def getvalue(ino):
  global totalStored,totalHoles,sectorProofs
  if ino in values:return values[ino]
  size=inodes[ino]['size'];out=bytearray(size);runs=[];at=0
  for logical,z in extents.get(ino,[]):
   assert logical>=at and logical<=size and len(z)>=21;ram=u64(z,8);comp=z[16];assert z[17:20]==b'\0'*3;kind=z[20]
   if logical>at:totalHoles+=logical-at
   if kind==0:
    assert logical==0;rawInline=decode(comp,z[21:],ram);data=rawInline
    if inodes[ino]['mode']&0xf000==0xa000:assert ram==size+1 and rawInline[-1]==0;data=rawInline[:-1]
    else:assert ram==size
    out[:len(data)]=data;runs.append(dict(logical=0,bytes=len(data),inline=True,compression=comp,sha=sha(data),rawInlineSHA=sha(rawInline),ramBytes=ram,stored=len(z)-21,storedSHA=sha(z[21:])));totalStored+=len(z)-21;at=len(data);continue
   assert kind==1 and len(z)==53;disk,diskBytes,offset,n=struct.unpack_from('<QQQQ',z,21);take=min(n,size-logical);assert take>=0 and offset+n<=ram
   if disk==0:assert diskBytes==0;raw=b'';data=b'\0'*take;totalHoles+=take;offsets=[];sectors=[]
   else:
    offsets=mapping(disk,diskBytes);raw=b[offsets[0]:offsets[0]+diskBytes];assert all(b[o:o+diskBytes]==raw for o in offsets);sectors=[]
    for j in range(0,diskBytes,sector):
     expected=csums[disk+j];part=raw[j:j+sector];assert digest(part,typ)==expected;sectors.append(dict(logical=disk+j,offset=offsets[0]+j,sha=sha(part),checksum=expected.hex()));sectorProofs+=1
    decoded=decode(comp,raw,ram);data=decoded[offset:offset+take];assert len(data)==take;totalStored+=diskBytes
   out[logical:logical+take]=data;at=logical+take;runs.append(dict(logical=logical,bytes=take,inline=False,compression=comp,disk=disk,diskBytes=diskBytes,extentOffset=offset,ramBytes=ram,sha=sha(data),storedSHA=sha(raw),physical=offsets,sectors=sectors))
  if at<size:totalHoles+=size-at
  values[ino]=dict(size=size,sha=sha(out),runs=runs);return values[ino]
 entries=[];seen=set()
 def walk(ino,path,parent):
  v=inodes[ino];kind=v['mode']&0xf000;r=dict(v,path=path,parent=parent,xattrs=xattrs.get(ino,[]))
  if kind in (0x8000,0xa000):r.update(getvalue(ino))
  entries.append(r)
  if kind==0x4000:
   assert ino not in seen;seen.add(ino)
   for d in dirs.get(ino,[]):walk(d['child'],path.rstrip('/')+'/'+d['name'],ino)
 walk(roots[5]['dirid'],'/',roots[5]['dirid']);want={x['path']:x for x in q['files']};got={x['path']:x for x in entries if x['mode']&0xf000==0x8000};assert set(want)==set(got)
 for path,x in want.items():assert got[path]['size']==x['size'] and got[path]['sha']==x['sha']
 assert got['/tiny']['inode']==got['/alias']['inode'] and got['/tiny']['links']==2
 link=next(x for x in entries if x['path']=='/link');assert link['sha']==q['linkSHA'];attr=next(x for x in entries if x['path']=='/nested/file-000')['xattrs'];assert len(attr)==1 and attr[0]['sha']==q['xattrSHA']
 assert all(0<=x['mtimeNsec']<1000000000 for x in entries);rows.append(dict(file=q['file'],sourceSHA=q['sourceSHA'],rows=[{k:x[k] for k in ('path','inode','mtimeSec','mtimeNsec','recordSHA')} for x in entries]))
print(json.dumps(dict(rows=rows),separators=(',',':')))
