#!/usr/bin/env python3
"""Independent LZ4F streaming and mixed-producer controls on pinned real payloads."""
from pathlib import Path
import ctypes as C
import hashlib, sys
prior,held,out=map(Path,sys.argv[1:]);out.mkdir(parents=True,exist_ok=True)
l=C.CDLL("liblz4.so.1")
I,U,S,P=C.c_int,C.c_uint32,C.c_size_t,C.c_void_p
class Info(C.Structure):
 _fields_=[("blockSize",I),("mode",I),("checksum",I),("type",I),("size",C.c_ulonglong),("dict",U),("blockChecksum",I)]
class Pref(C.Structure):
 _fields_=[("info",Info),("level",I),("flush",U),("decodeSpeed",U),("reserved",U*3)]
def bind(n, r, *args):
 f=getattr(l,n);f.restype=r;f.argtypes=args;return f
ism=bind("LZ4F_isError",U,S)
new=bind("LZ4F_createCompressionContext",S,C.POINTER(P),U)
free=bind("LZ4F_freeCompressionContext",S,P)
start=bind("LZ4F_compressBegin",S,P,P,S,P)
write=bind("LZ4F_compressUpdate",S,P,P,S,P,S,P)
finish=bind("LZ4F_compressEnd",S,P,P,S,P)
newd=bind("LZ4F_createDecompressionContext",S,C.POINTER(P),U)
freed=bind("LZ4F_freeDecompressionContext",S,P)
decode=bind("LZ4F_decompress",S,P,P,C.POINTER(S),P,C.POINTER(S),P)
ver=bind("LZ4_versionNumber",I)()
print("liblz4",ver)
def checked(v):
 assert not ism(v),v
 return int(v)
def encode(body,level,width):
 ctx=P()
 checked(new(C.byref(ctx),100))
 pref=Pref(Info(5,0,1,0,len(body),0,1),level,1,0,(U*3)())
 out=C.create_string_buffer(512<<10)
 try:
  k=checked(start(ctx,out,len(out),C.byref(pref))); z=bytearray(out.raw[:k])
  for at in range(0,len(body),width):
   chunk=body[at:at+width]
   handle=C.create_string_buffer(chunk)
   k=checked(write(ctx,out,len(out),handle,len(chunk),None)); z.extend(out.raw[:k])
  k=checked(finish(ctx,out,len(out),None)); z.extend(out.raw[:k])
  return bytes(z)
 finally:checked(free(ctx))
def verify(wire,expected):
 ctx=P()
 checked(newd(C.byref(ctx),100))
 try:
  inp=C.create_string_buffer(wire)
  out=C.create_string_buffer(len(expected)+1)
  si=oi=0
  while True:
   s,d=S(len(wire)-si),S(len(out)-oi)
   more=checked(decode(ctx,C.addressof(out)+oi,C.byref(d),C.addressof(inp)+si,C.byref(s),None))
   si+=s.value;oi+=d.value
   if not more: break
   assert s.value or d.value
  assert si==len(wire) and oi==len(expected) and out.raw[:oi]==expected
 finally:checked(freed(ctx))
def split(w):
 head=15
 assert w[4]&8 and w[4]&16
 pos=head; units=[]
 while True:
  n=int.from_bytes(w[pos:pos+4],"little")
  if n==0:break
  end=pos+8+(n&0x7fffffff)
  units.append(w[pos:end]);pos=end
 return w[:head],units,w[pos:]
records=[]
for name,path in {"checker":prior/"checker.full","sqlite":held/"sqlite.full","mapdata":held/"mapdata.full"}.items():
 body=path.read_bytes()
 (out/(name+".plain")).write_bytes(body)
 layouts=[25093,63391,183301] if name=="checker" else [25093,63391]
 def record(k,z):
  verify(z,body)
  wire=k+".lz4"
  (out/wire).write_bytes(z)
  print(k,len(body),len(z),hashlib.sha256(body).hexdigest(),hashlib.sha256(z).hexdigest())
  records.append((wire,name+".plain"))
 for w in layouts:
  fast=encode(body,0,w); hi=encode(body,9,w)
  record("%s.%d.ext0"%(name,w),fast)
  record("%s.%d.ext9"%(name,w),hi)
  if w==25093:
   other=encode(body,12,w)
   record("%s.%d.ext12"%(name,w),other)
   hdr,fa,foot=split(fast); h2,ha,ft2=split(hi)
   assert hdr==h2 and foot==ft2 and len(fa)==len(ha)
   for tag,base,alt in [("mixFast",fa,ha),("mixHC",ha,fa)]:
    pieces=[x if i%5>=2 else alt[i] for i,x in enumerate(base)]
    record("%s.%d.%s"%(name,w,tag),hdr+b"".join(pieces)+foot)
# Independent witness for the contiguous prefix profile as opposed to the
# separate-input external history profile used by the stream corpus above.
for old,new in [("checker.link.b4.frame.lz4","checker.65536.oneShot0"),("checker.link.b5.frame.lz4","checker.262144.oneShot0")]:
 body=(prior/"checker.full").read_bytes()
 z=(prior/old).read_bytes()
 verify(z,body)
 wire=new+".lz4"
 (out/wire).write_bytes(z)
 print(new,len(body),len(z),hashlib.sha256(body).hexdigest(),hashlib.sha256(z).hexdigest())
 records.append((wire,"checker.plain"))
(out/"manifest.tsv").write_text("".join("\t".join(x)+"\n" for x in records))
