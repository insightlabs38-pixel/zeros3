#!/usr/bin/env python3
"""Shared-frame economics against captured native optimizer entries (stdlib only)."""
from collections import Counter
from hashlib import sha256
from pathlib import Path
import os,random,struct,sys,tempfile,time,zlib
HEAD=struct.Struct("<4sI")
ITEM=struct.Struct("<33sIIII")
GROUP=struct.Struct("<IB32s")
LIMIT=64<<20

def crc_table():
 out=[]
 for i in range(256):
  n=i
  for _ in range(8):n=(n>>1)^((0x82f63b78) if n&1 else 0)
  out.append(n)
 return out
TAB=crc_table()
def crc(data):
 n=0xffffffff
 for b in data:n=(n>>8)^TAB[(n^b)&255]
 return n^0xffffffff
def inflate(enc,n):
 d=zlib.decompressobj(-15)
 raw=d.decompress(enc,n+1)
 if len(raw)>n or not d.eof or d.unused_data or d.unconsumed_tail:raise ValueError("invalid or excessive raw deflate")
 return raw
def deflate(raw):
 c=zlib.compressobj(1,zlib.DEFLATED,-15)
 return c.compress(raw)+c.flush()
def capture(path):
 rows=[]
 for f in sorted(path.iterdir()):
  k=f.name[0].encode()+bytes.fromhex(f.name[1:]);b=f.read_bytes()
  if len(k)!=33 or len(b)<45 or len(b)>LIMIT or b[4:37]!=k or len(b)-45!=int.from_bytes(b[37:41],"little") or crc(b[:-4])!=int.from_bytes(b[-4:],"little"):raise ValueError("bad native frame")
  rows.append((k,b,inflate(b[41:-4],LIMIT)))
 return rows
def sim(raw):
 # Input-agnostic sampled content sketch. Exclude offsets, particularly
 # constructor order and digest bytes in filenames, from similarity scoring.
 z=Counter(raw[:256]); z.update(raw[-256:])
 sig=tuple(b for b,count in sorted(z.items(),key=lambda kv:(-kv[1],kv[0]))[:4])
 return sig
def build(rows,mode,cap):
 if mode=="native" or mode=="solo":
  for r in rows:yield [r]
  return
 order=sorted(rows,key=lambda r:(r[0][:1],((len(r[2]).bit_length() // 2,sim(r[2])) if mode=="similar" else ()),r[0]))
 g=[];n=0
 for r in order:
  if g and (n+len(r[2])>cap or g[0][0][:1]!=r[0][:1]):
   yield g;g=[];n=0
  g.append(r);n+=len(r[2])
 if g:yield g

def workload(rows, mode, cap, seq):
 byKey={r[0]:r[2] for r in rows}
 origBy={r[0]:r[1] for r in rows}
 grouped=list(build(rows,mode,cap))
 index=bytearray(HEAD.pack(b"PC52",len(rows)))
 data=bytearray()
 for g in grouped:
  start=len(data)
  if mode=="native":
   k,b,r=g[0];data+=b
   index+=ITEM.pack(k,start,len(b),0,len(r))
  else:
   raw=b"".join(r[2] for r in g);b=deflate(raw)
   data+=GROUP.pack(len(raw),1,sha256(raw).digest())+b
   off=0
   for k,_,r in g:
    index+=ITEM.pack(k,start,GROUP.size+len(b),off,len(r));off+=len(r)
 with tempfile.TemporaryDirectory() as dd:
  p=Path(dd); pp=p/"payload";ip=p/"index"
  for f,raw in ((pp,data),(ip,index)):
   with f.open("xb") as io:io.write(raw);io.flush();os.fsync(io.fileno())
  snapshot=ip.read_bytes()
  if sha256(snapshot).digest()!=sha256(index).digest() or HEAD.unpack_from(snapshot)!=(b"PC52",len(rows)):raise ValueError("index receipt mismatch")
  entries={}
  for i in range(HEAD.size,len(snapshot),ITEM.size):
   k,off,n,inner,rawlen=ITEM.unpack_from(snapshot,i)
   if k in entries or k not in byKey or off+n>len(data) or rawlen>LIMIT:raise ValueError("invalid descriptor")
   entries[k]=(off,n,inner,rawlen)
  if set(entries)!=set(byKey):raise ValueError("not exact entry membership")
  with pp.open("rb",buffering=0) as io:
   def lookup(k):
    off,n,inner,rawlen=entries[k]
    io.seek(off);b=io.read(n)
    if len(b)!=n:raise ValueError("short frame")
    if mode=="native":
     # Prevalidated CRC on original input; exact original native frame remains
     # the comparison. Candidate authenticates entire newly encoded group.
     if b!=origBy[k]:raise ValueError("native frame changed")
     r=inflate(b[41:-4],rawlen)
     return r,len(r),n
    sz,c,d=GROUP.unpack_from(b)
    if c!=1 or sz>LIMIT or inner+rawlen>sz:raise ValueError("group bound")
    r=inflate(b[GROUP.size:],sz)
    if len(r)!=sz or sha256(r).digest()!=d:raise ValueError("group receipt mismatch")
    return r[inner:inner+rawlen],sz,n
   for k,r in byKey.items():
    if lookup(k)[0]!=r:raise ValueError("payload differs")
   checks=0; plain=amp=read=0
   t0=time.thread_time_ns()
   for k in seq:
    r,n,b=lookup(k)
    if r!=byKey[k]:raise ValueError("probe differs")
    checks+=1;plain+=len(r);amp+=n;read+=b
   cpu=time.thread_time_ns()-t0
  return len(data)+len(index),pp.stat().st_blocks*512+ip.stat().st_blocks*512,len(grouped),checks,plain,amp,read,cpu

def run(root):
 for family in sorted(root.iterdir()):
  if not family.is_dir():continue
  rows=capture(family)
  weights={"F":1,"D":1,"P":4,"E":1}
  keys=[r[0] for r in rows]
  seq=random.Random(352).choices(keys,weights=[weights.get(chr(k[0]),1) for k in keys],k=4096)
  for rep in range(2):
   for mode,cap in (("native",0),("solo",0),("kind",32768),("similar",32768),("kind",131072),("similar",131072),("native",0)):
    metrics=workload(rows,mode,cap,seq)
    print("LR352",family.name,rep,mode,cap,*metrics,flush=True)

if __name__=="__main__":
 print("family rep mode cap logical_disk ext4_disk groups reads wanted_payload decoded_bytes read_bytes cpu_ns",flush=True)
 run(Path(sys.argv[1]))
