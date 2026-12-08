#!/usr/bin/env python3
from collections import Counter,defaultdict
from hashlib import sha256
from pathlib import Path
import os,random,struct,sys,tempfile,time,zlib
from groups import capture,inflate,LIMIT

INDEX=struct.Struct("<33sIII?32s")
DHEAD=struct.Struct("<BI")
SIZES=(0,1024,4096,8192)

def train(rows,cap):
 corpus=defaultdict(list)
 for k,_,raw in rows:corpus[k[0]].append(raw)
 out={}
 for k,ss in corpus.items():
  if len(ss)<8:continue
  cnt=Counter()
  for r in ss:
   # Fixed striding and prefix/suffix bounds avoid tuning a sampled position
   # to any held-out bytes. Count once per item, not a repeated local run.
   chunks=set()
   for part in (r[:32768],r[-32768:]):
    chunks.update(part[i:i+16] for i in range(0,len(part)-15,4))
   cnt.update(chunks)
  frags=sorted((n,x) for x,n in cnt.items() if n>=2)
  if frags:out[k]=b"".join(x for _,x in frags[-(cap//16):])
 return out

def deflate(raw,preset):
 if preset:
  c=zlib.compressobj(1,zlib.DEFLATED,-15,zdict=preset)
 else:
  c=zlib.compressobj(1,zlib.DEFLATED,-15)
 return c.compress(raw)+c.flush()

def put(p,b):
 with p.open("xb") as f:
  f.write(b);f.flush();os.fsync(f.fileno())
 return p.stat().st_blocks*512

def run(test,ds,mode,seq):
 pd=bytearray();ix=bytearray();db=bytearray()
 use=0;orig={k:(b,r) for k,b,r in test}
 for typ,p in sorted(ds.items()):db+=DHEAD.pack(typ,len(p))+p
 if db:db+=sha256(db).digest()
 for k,b,r in test:
  chosen=False
  if mode!="native":
   b=deflate(r,b"")
   if k[0] in ds:
    d=deflate(r,ds[k[0]])
    if len(d)<len(b):b=d;chosen=True;use+=1
  ix+=INDEX.pack(k,len(pd),len(b),len(r),chosen,sha256(r).digest())
  pd+=b
 with tempfile.TemporaryDirectory() as tmp:
  tmp=Path(tmp); p=tmp/"data";j=tmp/"index";d=tmp/"dict"
  phys=put(p,pd)+put(j,ix)+(put(d,db) if db else 0)
  st=time.thread_time_ns();rd={}
  if db:
   v=d.read_bytes()
   if len(v)<32 or sha256(v[:-32]).digest()!=v[-32:]:raise ValueError("dictionary digest")
   i=0
   while i<len(v)-32:
    typ,sz=DHEAD.unpack_from(v,i);i+=DHEAD.size
    if typ in rd or sz>8192 or i+sz>len(v)-32:raise ValueError("dictionary geometry")
    rd[typ]=v[i:i+sz];i+=sz
   if rd!=ds:raise ValueError("dictionary differs")
  dload=time.thread_time_ns()-st
  rx=j.read_bytes()
  if sha256(rx).digest()!=sha256(ix).digest():raise ValueError("index digest")
  entries={}
  for k,off,sz,plain,policy,digest in INDEX.iter_unpack(rx):
   if k in entries or k not in orig or off+sz>len(pd) or plain>LIMIT:raise ValueError("index geometry")
   if policy and k[0] not in rd:raise ValueError("unknown dictionary")
   entries[k]=(off,sz,plain,policy,digest)
  if len(entries)!=len(test):raise ValueError("coverage")
  with p.open("rb",buffering=0) as f:
   def read(k):
    off,sz,n,policy,dig=entries[k];f.seek(off);b=f.read(sz)
    if len(b)!=sz:raise ValueError("short read")
    if mode=="native":
     if b!=orig[k][0]:raise ValueError("native frame changed")
     b=b[41:-4]
    if policy:
     z=zlib.decompressobj(-15,zdict=rd[k[0]]);v=z.decompress(b,n+1)
     if len(v)>n or not z.eof or z.unused_data or z.unconsumed_tail:raise ValueError("dictionary deflate bound")
    else:v=inflate(b,n)
    if len(v)!=n or sha256(v).digest()!=dig:raise ValueError("payload receipt")
    return v,sz
   for k,(_,v) in orig.items():
    if read(k)[0]!=v:raise ValueError("held-out payload differs")
   sense=0;start=time.thread_time_ns()
   for k in seq:
    v,n=read(k)
    if v!=orig[k][1]:raise ValueError("decoded payload differs")
    sense+=n
   wall=time.thread_time_ns()-start
 return phys,len(pd)+len(ix)+len(db),len(db),use,dload,wall,sense

if __name__=="__main__":
 print("family repeat mode cap train heldout disk logical dictionary_bytes uses dict_load_ns probe_cpu_ns read_bytes reads",flush=True)
 for f in sorted(Path(sys.argv[1]).iterdir()):
  if not f.is_dir():continue
  a=[];h=[]
  for r in capture(f):
   (a if sha256(r[2]).digest()[0]<64 else h).append(r)
  held={sha256(r[2]).digest() for r in h}
  if any(sha256(r[2]).digest() in held for r in a):raise ValueError("cross-split duplicate")
  seq=random.Random(353).choices([x[0] for x in h],weights=[4 if x[0][0]==80 else 1 for x in h],k=4096)
  dicts={cap:train(a,cap) for cap in SIZES if cap}
  for rep in range(2):
   for mode,cap in (("native",0),("solo",0),("preset",1024),("preset",4096),("preset",8192),("native",0)):
    m=run(h,dicts.get(cap,{}),mode,seq)
    print(f.name,rep,mode,cap,len(a),len(h),*m,len(seq),flush=True)
