#!/usr/bin/env python3
from collections import Counter
from hashlib import sha256
from pathlib import Path
import os,struct,sys,tempfile
from groups import capture

HEAD=struct.Struct("<4sI")
ROW=struct.Struct("<33sIII")

def put(p,b):
 with p.open("xb") as f:
  f.write(b);f.flush();os.fsync(f.fileno())
 return p.stat().st_blocks*512

def split(rows,cap):
 q=[];size=0;unit=0
 for k,b,_ in rows:
  if q and size+len(b)>cap:
   yield unit,q
   unit+=1;q=[];size=0
  q.append((k,b));size+=len(b)
 if q:yield unit,q

def materialize(rows,keep,cap,splitk):
 with tempfile.TemporaryDirectory() as temp:
  root=Path(temp);loose=root/"loose";loose.mkdir()
  placed={k:b for k,b,_ in rows if k in keep}
  packed=loosealloc=written=checked=0
  bodies=bytearray(HEAD.pack(b"MA54",0)); rec={}
  mutable=Counter()
  for k,b,_ in rows:
   if k in keep and k[:1] in splitk:
    p=loose/k.hex()
    loosealloc+=put(p,b);written+=len(b);mutable[k[:1]]+=1
  cache=[r for r in rows if r[0] in keep and r[0][:1] not in splitk]
  for i,g in split(cache,cap):
   raw=b"";pack=root/f"{i}.pack"
   for k,b in g:
    bodies+=ROW.pack(k,i,len(raw),len(b))
    raw+=b
   packed+=put(pack,raw);written+=len(raw)
  if cache:
   HEAD.pack_into(bodies,0,b"MA54",len(cache))
   p=root/"index";packed+=put(p,bodies);written+=len(bodies)
   read=p.read_bytes()
   if sha256(read).digest()!=sha256(bodies).digest():raise ValueError("rethydrated index differs")
   magic,n=HEAD.unpack_from(read)
   if magic!=b"MA54" or len(read)!=n*ROW.size+HEAD.size:raise ValueError("index shape")
   for k,i,off,sz in ROW.iter_unpack(read[HEAD.size:]):
    if k in rec or k[:1] in splitk:raise ValueError("invalid packed key")
    rec[k]=(i,off,sz)
  for k,b,_ in rows:
   if k in rec:
    i,off,n=rec[k]
    with (root/f"{i}.pack").open("rb") as f:
     f.seek(off);out=f.read(n)
   elif (loose/k.hex()).exists():out=(loose/k.hex()).read_bytes()
   else:out=None
   if out!=placed.get(k):raise ValueError("exact liveness mismatch")
   checked+=1
  return packed,loosealloc,written,len(cache),sum(mutable.values()),checked

if __name__=="__main__":
 print("family phase cap keep_loose packed_blocks loose_blocks all_output_bytes packed_entries loose_entries exact_queries",flush=True)
 for f in sorted(Path(sys.argv[1]).iterdir()):
  if not f.is_dir():continue
  rows=capture(f/"before")
  keys={k for k,*_ in rows}
  live={v[0].encode()+bytes.fromhex(v[1:]) for v in (f/"retained.txt").read_text().splitlines() if v}
  if not live<=keys:raise ValueError("survivor mask mismatches input")
  for name,mask in (("before",keys),("after",live)):
   for cap in (32768,131072):
    for label,loose in (("none",()),("R",(b"R",)),("RE",(b"R",b"E"))):
     print(f.name,name,cap,label,*materialize(rows,mask,cap,loose),flush=True)
