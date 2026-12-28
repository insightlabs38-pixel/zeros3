import ctypes,hashlib,json,pathlib,struct,sys,zlib
src=pathlib.Path(sys.argv[1]);libdir=pathlib.Path(sys.argv[2]);dest=pathlib.Path(sys.argv[3]);dest.mkdir(parents=True,exist_ok=True)
lib=ctypes.CDLL(str(libdir/'libhtscodecs-reference.so'));libc=ctypes.CDLL(None);libc.free.argtypes=[ctypes.c_void_p]
dec=lib.rans_uncompress;dec.argtypes=[ctypes.c_void_p,ctypes.c_uint,ctypes.POINTER(ctypes.c_uint)];dec.restype=ctypes.c_void_p
enc=lib.rans_compress;enc.argtypes=[ctypes.c_void_p,ctypes.c_uint,ctypes.POINTER(ctypes.c_uint),ctypes.c_int];enc.restype=ctypes.c_void_p
def call(fn,b,*a):
 buf=ctypes.create_string_buffer(b);n=ctypes.c_uint();p=fn(buf,len(b),ctypes.byref(n),*a);assert p
 try:return ctypes.string_at(p,n.value)
 finally:libc.free(p)
def read_itf(b,p):
 x=b[p];p+=1
 if x<128:return x,p
 if x<192:n=1;v=x&63
 elif x<224:n=2;v=x&31
 elif x<240:n=3;v=x&15
 else:return ((x&15)<<28)|(b[p]<<20)|(b[p+1]<<12)|(b[p+2]<<4)|(b[p+3]&15),p+4
 for _ in range(n):v=(v<<8)|b[p];p+=1
 return v,p
def put_itf(v):
 assert 0<=v<1<<32
 if v<1<<7:return bytes([v])
 if v<1<<14:return bytes([128|(v>>8),v&255])
 if v<1<<21:return bytes([192|(v>>16),(v>>8)&255,v&255])
 if v<1<<28:return bytes([224|(v>>24),(v>>16)&255,(v>>8)&255,v&255])
 return bytes([240|(v>>28),(v>>20)&255,(v>>12)&255,(v>>4)&255,v&15])
def skip_ltf(b,p):
 x=b[p];n=0
 while n<8 and x&(128>>n):n+=1
 return p+1+n
def sha(b):return hashlib.sha256(b).hexdigest()
def u32(b,p):return struct.unpack_from('<I',b,p)[0]
def crc(b):return struct.pack('<I',zlib.crc32(b))
def transform(b,order):
 assert b[:4]==b'CRAM' and b[4]==3 and b[5]==0
 out=bytearray(b[:26]);at=26;meta=[];changed=0
 while at<len(b):
  c=at;length=u32(b,at);at+=4
  for _ in range(4):v,at=read_itf(b,at)
  at=skip_ltf(b,at);at=skip_ltf(b,at)
  nb,at=read_itf(b,at);nl,at=read_itf(b,at);prefix=b[c+4:at]
  landmarks=[]
  for _ in range(nl):v,at=read_itf(b,at);landmarks.append(v)
  assert u32(b,at)==zlib.crc32(b[c:at]);at+=4;body=at;end=body+length
  newbody=bytearray();locations={};blockmeta=[]
  for _ in range(nb):
   q=at;locations[q-body]=len(newbody);method,typ=b[at:at+2];at+=2;cid,at=read_itf(b,at);idhdr=b[q:at]
   n,at=read_itf(b,at);rawField=at;plain,at=read_itf(b,at);sizeEncoding=b[rawField:at];payload=b[at:at+n];at+=n
   assert u32(b,at)==zlib.crc32(b[q:at]);at+=4
   if method==4 and plain>0:
    decoded=call(dec,payload);assert len(decoded)==plain
    new=payload if order is None else call(enc,decoded,order)
    assert call(dec,new)==decoded;digest=sha(decoded)
    if new!=payload:changed+=1
   else:new=payload;digest=sha(payload)
   blockmeta.append((method,typ,cid,plain,digest))
   if new==payload:newbody.extend(b[q:at])
   else:
    blob=idhdr+put_itf(len(new))+sizeEncoding+new;newbody.extend(blob+crc(blob))
  assert at<=end
  pad=b[at:end];newbody.extend(pad);at=end
  marks=[locations[x] for x in landmarks]
  header=struct.pack('<I',len(newbody))+prefix+b''.join(put_itf(x) for x in marks)
  out.extend(header+crc(header)+newbody)
  # unchanged semantic container fields, exact block IDs and decoded contents;
  # landmark geometry is rederived from the corresponding block identity.
  meta.append((prefix.hex(),blockmeta,tuple(list(locations).index(x) for x in landmarks),sha(pad)))
 return bytes(out),meta,changed
rows=[]
for name in ('largeaux-java.cram','quickcheck30.cram','range.cram'):
 raw=(src/name).read_bytes();orig,base,changed=transform(raw,None);assert orig==raw and not changed
 for order in (None,0,1):
  new,meta,n=transform(raw,order);again,meta2,zero=transform(new,None)
  assert new==again and base==meta==meta2 and zero==0
  path=name.replace('.cram','')+('-original' if order is None else '-order'+str(order))+'.cram'
  dest.joinpath(path).write_bytes(new);rows.append(dict(source=name,name=path,order=order,bytes=len(new),sha256=sha(new),changed_blocks=n))
dest.joinpath('manifest.json').write_text(json.dumps(rows,indent=2));print(json.dumps(rows,indent=2))
