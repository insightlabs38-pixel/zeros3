#!/usr/bin/env python3
"""Independent liblz4 frames spanning stored/compressed and checksum combinations."""
from pathlib import Path
import ctypes as C
import sys,hashlib
mapfile,noise,out=map(Path,sys.argv[1:])
out.mkdir(parents=True,exist_ok=True)
lib=C.CDLL("liblz4.so.1")
I,S,U,P=C.c_int,C.c_size_t,C.c_uint32,C.c_void_p
class Frame(C.Structure):
 _fields_=[("blockSizeID",I),("blockMode",I),("contentChecksumFlag",I),("frameType",I),
           ("contentSize",C.c_ulonglong),("dictID",U),("blockChecksumFlag",I)]
class Pref(C.Structure):
 _fields_=[("frameInfo",Frame),("compressionLevel",I),("autoFlush",U),("favorDecSpeed",U),("reserved",U*3)]
def fn(name,restype,*args):
 f=getattr(lib,name);f.restype=restype;f.argtypes=args;return f
bound=fn("LZ4F_compressFrameBound",S,S,P)
comp=fn("LZ4F_compressFrame",S,P,S,P,S,P)
err=fn("LZ4F_isError",U,S)
version=fn("LZ4_versionNumber",I)
print("liblz4",version())
cases=[]
for name,body in [("map",mapfile.read_bytes()),("stored",noise.read_bytes()),("empty",b"")]:
 base=name+".plain"
 (out/base).write_bytes(body)
 for mode,c,blk in [(0,0,0),(0,1,0),(1,0,0),(1,1,0),(0,1,1),(1,1,1)]:
  info=Pref(Frame(4,mode,c,0,len(body),0,blk),0,0,0,(U*3)())
  n=bound(len(body),C.byref(info));alloc=C.create_string_buffer(n)
  size=comp(alloc,n,body,len(body),C.byref(info));assert not err(size)
  w="%s.%d%d%d.frame.lz4"%(name,mode,c,blk)
  wire=alloc.raw[:size]
  (out/w).write_bytes(wire)
  cases.append(w+"\t"+base+"\n")
  print(w,len(body),len(wire),hashlib.sha256(body).hexdigest(),hashlib.sha256(wire).hexdigest())
(out/"extra.tsv").write_text("".join(cases))
