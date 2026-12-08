#!/usr/bin/env python3
from collections import OrderedDict
from hashlib import sha256
from pathlib import Path
import os,struct,sys,tempfile,time
from groups import capture,deflate,inflate,sim
CAP=32768
ENTRY=struct.Struct("<33sIIII?")
GROUP=struct.Struct("<I32s")
MAX=64<<20

def split(rows):
 k0=None;s=0;r=[]
 for x in rows:
  n=len(x[2]);k=x[0][:1]
  if r and (s+n>CAP or k0!=k):yield r;r=[];s=0
  r.append(x);s+=n;k0=k
 if r:yield r
def layout(rows,mode,rank):
 if mode=="native":
  for x in rows:yield [x]
  return
 if mode in ("observed","P","PD"):
  choose=b"P" if mode=="P" else b"PD" if mode=="PD" else bytes(range(256))
  keep=[r for r in rows if r[0][0] in choose]
  for r in rows:
   if r[0][0] not in choose:yield [r]
  yield from split(sorted(keep,key=lambda x:(x[0][:1],rank.get(x[0],2**63),x[0])))
 else:
  yield from split(sorted(rows,key=lambda x:(x[0][:1],len(x[2]).bit_length()//2,sim(x[2]),x[0])))
def put(p,b):
 with p.open("xb") as f:
  f.write(b);f.flush();os.fsync(f.fileno())
 return p.stat().st_blocks*512
def test(rows,mode,rank,samples):
 orig={r[0]:(r[1],r[2]) for r in rows}
 z=bytearray();i=bytearray()
 for g in layout(rows,mode,rank):
  at=len(z)
  if len(g)==1:
   k,b,r=g[0];z+=b;i+=ENTRY.pack(k,at,len(b),0,len(r),False)
  else:
   merged=b"".join(r for _,_,r in g);b=deflate(merged)
   z+=GROUP.pack(len(merged),sha256(merged).digest())+b
   at2=0
   for k,_,r in g:
    i+=ENTRY.pack(k,at,len(z)-at,at2,len(r),True);at2+=len(r)
 with tempfile.TemporaryDirectory() as d:
  p=Path(d);disk=put(p/"cache",z)+put(p/"index",i)
  ii=(p/"index").read_bytes()
  if sha256(ii).digest()!=sha256(i).digest():raise ValueError("index authentication")
  ix={}
  for k,off,n,dx,l,group in ENTRY.iter_unpack(ii):
   if k in ix or k not in orig or off+n>len(z) or l>MAX:raise ValueError("index bounds")
   ix[k]=(off,n,dx,l,group)
  if len(ix)!=len(orig):raise ValueError("index coverage")
  with (p/"cache").open("rb",buffering=0) as f:
   def read(k,cache,lim,counters):
    at,n,dx,want,group=ix[k]
    if at in cache:
     r=cache[at];cache.move_to_end(at);counters[0]+=1
    else:
     f.seek(at);b=f.read(n)
     if len(b)!=n:raise ValueError("archive truncated")
     if not group:
      if b!=orig[k][0]:raise ValueError("native raw frame changed")
      r=inflate(b[41:-4],want)
     else:
      m,sha=GROUP.unpack_from(b)
      if m>MAX or dx+want>m:raise ValueError("group bound")
      r=inflate(b[GROUP.size:],m)
      if len(r)!=m or sha256(r).digest()!=sha:raise ValueError("group payload mismatch")
     counters[1]+=len(r);counters[2]+=len(b)
     if group and lim and len(r)<=lim:
      while counters[3]+len(r)>lim:counters[3]-=len(cache.popitem(last=False)[1])
      cache[at]=r;counters[3]+=len(r);counters[4]=max(counters[4],counters[3])
     elif group and lim:counters[5]+=1
    x=r[dx:dx+want]
    if x!=orig[k][1]:raise ValueError("decoded entry differs")
    return len(x)
   for k in ix:read(k,{},0,[0]*6)
   for phase,seq in samples.items():
    if phase=="pre-scope":continue
    for memory in ((0,) if mode=="native" else (262144,)):
     counters=[0]*6;want=0
     for _ in range(2):
      cache=OrderedDict();counters[3]=0
      st=time.thread_time_ns()
      for k in seq:want+=read(k,cache,memory,counters)
      dur=time.thread_time_ns()-st
      print(phase,mode,memory,disk,len(seq),*counters[:3],counters[4],counters[5],want,dur,flush=True)
      counters=[0]*6;want=0
def run(root):
 for f in sorted(root.iterdir()):
  q=f/"packed"
  if not (q/"trace.tsv").is_file() or not (q/"final.txt").is_file() or not (f/"loose"/"final.txt").is_file():
   print("not-evaluable",f.name,"lifecycle incomplete",flush=True);continue
  rows=capture(q/"before");lookup={r[0] for r in rows}
  data={};rank={}
  for l in (q/"trace.tsv").read_text().splitlines():
   phase,key,p=l.split("\t")
   if p=="false":continue
   k=key[0].encode()+bytes.fromhex(key[1:])
   if k not in lookup:raise ValueError("unregistered packed frame")
   data.setdefault(phase,[]).append(k)
   if phase=="pre-scope" and k not in rank:rank[k]=len(rank)
  if not all(k in data for k in ("pre-scope","post-prune","warm")):
   print("not-evaluable",f.name,"missing actual old-frame phase",flush=True);continue
  for m in ("native","PD","native"):
   print("family",f.name,flush=True)
   test(rows,m,rank,data)
if __name__=="__main__":
 print("phase mode cap disk reads hits decoded_bytes read_bytes peak_decoded bypass wanted_payload cpu_ns",flush=True)
 run(Path(sys.argv[1]))
