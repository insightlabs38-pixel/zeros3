#!/usr/bin/env python3
"""Acquire disjoint tagged payloads and independent liblz4 encoded blocks."""
import ctypes as c, hashlib as h, pathlib as p, subprocess as s, sys
out=p.Path(sys.argv[1]);out.mkdir(parents=True,exist_ok=True)
lib=c.CDLL("liblz4.so.1")
p1,i=c.c_void_p,c.c_int
def bind(name,*args):
 f=getattr(lib,name);f.argtypes=args;f.restype=i;return f
version=bind("LZ4_versionNumber")
fast=bind("LZ4_compress_fast",p1,p1,i,i,i)
hc=bind("LZ4_compress_HC",p1,p1,i,i,i)
root="https://raw.githubusercontent.com/"
catalog={
 "sqlite":"sqlite/sqlite/version-3.47.2/src/vdbe.c",
 "goparser":"golang/go/go1.24.0/src/go/parser/parser.go",
 "zstdspec":"facebook/zstd/v1.5.7/doc/zstd_compression_format.md",
 "mapdata":"google/brotli/v1.2.0/tests/testdata/mapsdatazrh",
}
print("liblz4",version())
panel=[]
for name,x in catalog.items():
 dest=out/(name+".full")
 if not dest.is_file():
  s.run(["curl","-fLsS","--max-time","20",root+x,"-o",str(dest)],check=True)
 content=dest.read_bytes()
 print(name,len(content),h.sha256(content).hexdigest(),root+x)
 for n in sorted(set(min(v,len(content)) for v in (3081,13109,65546,65547,len(content)))):
  plain=content[:n]
  k=name+str(n)
  (out/(k+".plain")).write_bytes(plain)
  for a in (1,3,5,8,16,64,96,127,128,4096,10003,10009,10012):
   capacity=n+n//255+64
   outbuf=c.create_string_buffer(capacity)
   got=(hc if a>=10000 else fast)(plain,outbuf,n,capacity,a%10000)
   assert got>0
   wire=k+".l%d.lzb"%a
   (out/wire).write_bytes(outbuf.raw[:got])
   panel.append(("lz4",k+".plain",wire,str(a)))
(out/"manifest.tsv").write_text("".join("\t".join(v)+"\n" for v in panel))
