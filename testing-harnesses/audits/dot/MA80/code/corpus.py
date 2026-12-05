#!/usr/bin/env python3
"""Create additional independently encoded controls and verify the RFC dictionary image."""
import ctypes as C, hashlib as H, pathlib as P, sys, random
old,out=map(P.Path,sys.argv[1:]);out.mkdir(parents=True,exist_ok=True)
enc=C.CDLL("libbrotlienc.so.1");dec=C.CDLL("libbrotlidec.so.1");common=C.CDLL("libbrotlicommon.so.1")
ptr,size,integer=C.c_void_p,C.c_size_t,C.c_int
def bind(lib,name,result,*args):
 f=getattr(lib,name);f.restype=result;f.argtypes=args;return f
new=bind(enc,"BrotliEncoderCreateInstance",ptr,ptr,ptr,ptr)
drop=bind(enc,"BrotliEncoderDestroyInstance",None,ptr)
param=bind(enc,"BrotliEncoderSetParameter",integer,ptr,integer,C.c_uint32)
fn=bind(enc,"BrotliEncoderCompressStream",integer,ptr,integer,C.POINTER(size),C.POINTER(ptr),C.POINTER(size),C.POINTER(ptr),C.POINTER(size))
finished=bind(enc,"BrotliEncoderIsFinished",integer,ptr)
more=bind(enc,"BrotliEncoderHasMoreOutput",integer,ptr)
decode=bind(dec,"BrotliDecoderDecompress",integer,size,ptr,C.POINTER(size),ptr)
version=bind(enc,"BrotliEncoderVersion",C.c_uint32)
class Dict(C.Structure):
 _fields_=[("sizeBits",C.c_ubyte*32),("offset",C.c_uint32*32),("length",size),("data",ptr)]
dictionary=bind(common,"BrotliGetDictionary",C.POINTER(Dict))().contents
raw=C.string_at(dictionary.data,dictionary.length)
assert len(raw)==122784 and H.sha256(raw).hexdigest()=="20e42eb1b511c21806d4d227d07e5dd06877d8ce7b3a817f378f313653f35c70"
(out/"reference.dictionary").write_bytes(raw)
(out/"reference.layout").write_text(" ".join(map(str,dictionary.sizeBits))+"\n"+" ".join(map(str,dictionary.offset))+"\n")
print("producer",hex(version()),"dictionary",len(raw),H.sha256(raw).hexdigest())
def encode(parts,q=8,w=22):
 st=new(None,None,None);assert st
 try:
  assert param(st,1,q) and param(st,2,w)
  buffer=C.create_string_buffer(8<<20);avail_out=size(len(buffer));head=ptr(C.addressof(buffer));total=size(0)
  for op,data in parts:
   source=C.create_string_buffer(data);avail=size(len(data));inp=ptr(C.addressof(source))
   while True:
    assert fn(st,op,C.byref(avail),C.byref(inp),C.byref(avail_out),C.byref(head),C.byref(total))
    assert avail_out.value>0
    if avail.value==0 and not more(st) and (op!=2 or finished(st)): break
  assert finished(st)
  return buffer.raw[:len(buffer)-avail_out.value]
 finally:drop(st)
records=[]
rng=random.Random(871)
plain=rng.randbytes(524288)
longText=(old/"checker.full").read_bytes()
language=(old/"markdown.full").read_bytes()
shakespeare=(old/"shakespeare.full").read_bytes()
for name,data,q,w,events in [
 ("random-stored",plain,0,22,[(2,plain)]),
 ("repeat-period1",b"a"*(1<<20),8,22,[(2,b"a"*(1<<20))]),
 ("repeat-period17",b"0123456789abcdef!"*62000,8,22,[(2,b"0123456789abcdef!"*62000)]),
 ("long-ts",longText,9,22,[(2,longText)]),
 ("long-ts-q11",longText,11,22,[(2,longText)]),
 ("dictionary-text",language[:65000],9,20,[(2,language[:65000])]),
 ("metadata-flush",language+shakespeare,8,22,[(1,language),(3,plain[:98765]),(1,b""),(2,shakespeare)]),
 ("metadata-stored",plain[:262144]+plain[262144:393216],0,22,[(1,plain[:262144]),(3,plain[393216:]),(2,plain[262144:393216])]),
 ("narrow-window",longText[:612345],7,17,[(2,longText[:612345])]),
 ("mixed-repeat",shakespeare+b"abc"*75000+language,7,19,[(0,shakespeare),(1,b""),(0,b"abc"*75000),(2,language)]),
]:
 b=encode(events,q,w)
 z=C.create_string_buffer(len(data)+1); n=size(len(z))
 got=decode(len(b),b,C.byref(n),z)
 assert got==1 and n.value==len(data) and z.raw[:n.value]==data,(name,len(b),got,n.value,len(data),z.raw[:12],data[:12])
 (out/(name+".plain")).write_bytes(data);(out/(name+".br")).write_bytes(b)
 print(name,len(data),len(b),H.sha256(data).hexdigest(),H.sha256(b).hexdigest())
 records.append((name+".plain",name+".br"))
(out/"additional.tsv").write_text("".join("\t".join(x)+"\n" for x in records))
