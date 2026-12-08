#!/usr/bin/env python3
from hashlib import sha256
from pathlib import Path
import math,os,struct,sys,tempfile
from groups import capture
ROW=struct.Struct("<33sIII")
BLK=4096
def blocks(path):return path.stat().st_blocks*512
def charge(k):return math.ceil(k/BLK)*BLK
def write(path,b):
 with path.open("xb") as f:
  f.write(b);f.flush();os.fsync(f.fileno())
 return blocks(path)
def syncdir(root):
 fd=os.open(root,os.O_RDONLY|os.O_DIRECTORY)
 try:os.fsync(fd)
 finally:os.close(fd)
def index(parts,keep):
 b=bytearray()
 for i,generation,_,rel in parts:
  off=0
  for k,v in rel:
   if k in keep:b+=ROW.pack(k,i+generation*65536,off,len(v))
   off+=len(v)
 return sha256(b).digest()+bytes(b)
def parts(rows,target):
 p=[];n=0;ix=0
 for k,b,_ in rows:
  if p and n+len(b)>target:
   yield ix,0,p
   ix+=1;p=[];n=0
  p.append((k,b));n+=len(b)
 if p:yield ix,0,p
def filename(i,g):return f"p{i}.{g}"
def verify(root,ix,all_,keep):
 d=(root/ix).read_bytes()
 if len(d)<32 or sha256(d[32:]).digest()!=d[:32]:raise ValueError("index digest")
 visible={}
 for k,tag,off,sz in ROW.iter_unpack(d[32:]):
  if k in visible or k not in keep:raise ValueError("retired or duplicate key")
  g,i=divmod(tag,65536)
  with (root/filename(i,g)).open("rb") as f:
   f.seek(off); visible[k]=f.read(sz)
 if visible!={k:all_[k] for k in keep}:raise ValueError("visible payload mismatch")
 return len(all_)

def check(rows,keep,cap,extra,demand,policy):
 with tempfile.TemporaryDirectory() as temp:
  r=Path(temp);parts0=[]
  for i,g,e in parts(rows,cap):
   n=write(r/filename(i,g),b"".join(b for _,b in e))
   parts0.append((i,g,n,e))
  ix="refs";b=index(parts0,keep);ix_cost=write(r/ix,b);p=ix_cost+sum(p[2] for p in parts0)
  before=p;limit=before+extra;peak=p;parts1=[];retire=0;repack=0;byteswrite=0
  # The persisted exact index already excludes those keys, so completely
  # empty segments have no active logical references when removed.
  for i,g,n,e in parts0:
   if all(k not in keep for k,_ in e):
    (r/filename(i,g)).unlink();p-=n;retire+=1
   else:parts1.append((i,g,n,e))
  syncdir(r)
  whole=p
  if p+demand>limit and policy=="copy":
   candidates=[]
   for j,(i,g,n,e) in enumerate(parts1):
    live=[(k,b) for k,b in e if k in keep]
    raw=b"".join(b for _,b in live);estimate=charge(len(raw))
    if estimate<n:candidates.append((-(n-estimate)/max(estimate,1),i,j,raw,live,estimate))
   for _,i,j,raw,live,estimate in sorted(candidates):
    if p+demand<=limit:break
    _,g,n,_=parts1[j]
    new=list(parts1);new[j]=(i,g+1,estimate,live);b=index(new,keep)
    if p+estimate+charge(len(b))>limit:continue
    fs=write(r/filename(i,g+1),raw);new_ix=f"refs.{i}";fi=write(r/new_ix,b)
    if fs!=estimate or fi!=charge(len(b)):raise ValueError("ext4 file allocation differs from estimate on staged candidate")
    peak=max(peak,p+fs+fi)
    os.replace(r/new_ix,r/ix);syncdir(r)
    (r/filename(i,g)).unlink();syncdir(r);p+=fs-n+fi-ix_cost;ix_cost=fi
    parts1=new;repack+=1;byteswrite+=len(raw)+len(b)
  naive=sum(charge(len(v)) for k,v,_ in rows if k not in keep)
  would_naive=before-naive+demand<=limit
  admit=p+demand<=limit
  if admit:
   f=r/"next-admission";n=write(f,b"p"*demand)
   if n!=demand:raise ValueError("demand block receipt")
   p+=n;peak=max(peak,p)
  if max(p,peak)>limit or sum(blocks(path) for path in r.iterdir())!=p:raise ValueError("physical budget reconciliation")
  checks=verify(r,ix,{k:b for k,b,_ in rows},keep)
  return before,whole,p,peak,limit,retire,repack,byteswrite,int(would_naive),int(admit),checks
if __name__=="__main__":
 print("family segment cap_headroom demand policy before whole final peak limit dead copied rewrite_bytes naive_yes admit exact_key_probes",flush=True)
 for f in sorted(Path(sys.argv[1]).iterdir()):
  if not f.is_dir():continue
  rows=capture(f/"before")
  keep={p[0].encode()+bytes.fromhex(p[1:]) for p in (f/"retained.txt").read_text().splitlines()}
  for cap in (32768,131072):
   for extra in (0,32768):
    for demand in (16384,65536):
     for policy in ("whole","copy"):
      print(f.name,cap,extra,demand,policy,*check(rows,keep,cap,extra,demand,policy),flush=True)
