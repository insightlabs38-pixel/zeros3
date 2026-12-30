"""Independent actual OpenZFS send/redup records, Fletcher4 and byref data proof."""
import pathlib,sys,struct,json,hashlib,collections,zlib,zstandard,ctypes,ctypes.util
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
lib=ctypes.CDLL(ctypes.util.find_library('lz4'));lib.LZ4_decompress_safe.argtypes=[ctypes.c_void_p,ctypes.c_void_p,ctypes.c_int,ctypes.c_int];lib.LZ4_decompress_safe.restype=ctypes.c_int
def decode(codec,p,n):
 if codec==0:assert len(p)==n;return p,len(p)
 if codec==15:
  c=struct.unpack_from('>I',p)[0];assert c>0 and c+4<=len(p) and not any(p[c+4:]);raw=p[4:c+4];dst=ctypes.create_string_buffer(n);got=lib.LZ4_decompress_safe(raw,dst,len(raw),n);assert got==n;return dst.raw,c+4
 if codec==16:
  c,meta=struct.unpack_from('>II',p);assert c>0 and c+8<=len(p) and not any(p[c+8:]);d=zstandard.ZstdDecompressor().decompressobj();out=d.decompress(bytes.fromhex('28b52ffd')+p[8:c+8])+d.flush();assert d.eof and not d.unused_data and len(out)==n;return out,c+8
 if 5<=codec<=13:
  d=zlib.decompressobj();out=d.decompress(p)+d.flush();assert d.eof and not d.unconsumed_tail and not any(d.unused_data) and len(out)==n;return out,len(p)-len(d.unused_data)
 if codec==14:
  at=0;out=bytearray()
  while len(out)<n:
   k=1+p[at];at+=1
   if k<=64:assert at+k<=len(p);out+=p[at:at+k];at+=k
   else:out+=bytes(k-64)
   assert len(out)<=n
  assert not any(p[at:]);return bytes(out),at
 if codec==3:
  at=0;out=bytearray();mask=128;m=0
  while len(out)<n:
   mask<<=1
   if mask==256:mask=1;m=p[at];at+=1
   if m&mask:
    length=(p[at]>>2)+3;off=((p[at]<<8)|p[at+1])&1023;at+=2;assert 0<off<=len(out)
    for _ in range(min(length,n-len(out))):out.append(out[-off])
   else:out.append(p[at]);at+=1
  assert not any(p[at:]);return bytes(out),at
 raise ValueError(codec)
original=(root/'dedup.redup').read_bytes();assert sha(original)=='4bd0137207a4b79af5bdd7a3939b0b89adc405ed88d6b6adf8a3aae28f2bba55';expected,_,_=parse(original);rows=[]
for q in json.load(open('studies/4673/out/result.json'))['rows']:
 z=(root/q['file']).read_bytes();assert sha(z)==q['sha'];records,endian,counts=parse(z);assert len(records)==len(expected);writes=[];compressed=0;logical=physical=encoded=0
 for r,a in zip(records,expected):
  assert r['type']==a['type']
  if r['type']!=3:assert r['payloadSHA']==a['payloadSHA'];continue
  assert all(r[k]==a[k] for k in ('object','offsetFile','logical','toguid'));p=z[r['payloadOffset']:r['payloadOffset']+r['payloadBytes']];out,used=decode(r['compression'],p,r['logical']);assert sha(out)==a['payloadSHA'];logical+=len(out);physical+=len(p);encoded+=used;compressed+=r['compression']!=0;writes.append(dict(record=r['offset'],codec=r['compression'],sourceOffset=r['payloadOffset'],physicalBytes=len(p),encodedBytes=used,rawBytes=len(out),rawSHA=sha(out),physicalSHA=r['payloadSHA']))
 rows.append(dict(file=q['file'],sourceSHA=q['sha'],bytes=q['bytes'],recordCount=len(records),writeCount=len(writes),compressedCount=compressed,logicalBytes=logical,physicalBytes=physical,encodedBytes=encoded,writes=writes))
print(json.dumps(dict(rows=rows),separators=(',',':')))
