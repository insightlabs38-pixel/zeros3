import pathlib,struct,json,hashlib,math,sys
import numpy as np
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);rows=[];sources=[]
def sha(b):return hashlib.sha256(b).hexdigest()
def gguf(path):
 b=path.read_bytes();p=0
 def read(fmt):
  nonlocal p
  n=struct.calcsize("<"+fmt);r=struct.unpack_from("<"+fmt,b,p);p+=n;return r[0] if len(r)==1 else r
 def string():
  nonlocal p
  n=read("Q");s=b[p:p+n];assert len(s)==n;p+=n;return s.decode()
 def value(t):
  if t==8:return string()
  if t==9:
   ty=read("I");n=read("Q")
   return [value(ty) for _ in range(n)]
  return read({0:"B",1:"b",2:"H",3:"h",4:"I",5:"i",6:"f",7:"?",10:"Q",11:"q",12:"d"}[t])
 assert b[:4]==b"GGUF";p=4;v=read("I");assert v in (2,3);nt,nkv=read("QQ");align=32
 for _ in range(nkv):
  k=string();t=read("I");v=value(t)
  if k=="general.alignment":align=v
 ts=[]
 for _ in range(nt):
  name=string();nd=read("I");dim=[read("Q") for _ in range(nd)];ty=read("I");off=read("Q");ts.append((name,dim,ty,off))
 base=(p+align-1)//align*align;sources.append(dict(file=str(path.name),sha256=sha(b),bytes=len(b),tensor_count=nt))
 for name,shape,t,off in ts:
  if t not in (2,8):continue
  n=math.prod(shape);assert n%32==0;stride=18 if t==2 else 34;ln=n//32*stride;off+=base;raw=b[off:off+ln];assert len(raw)==ln
  blocks=np.frombuffer(raw,dtype="u1").reshape(-1,stride)
  scales=blocks[:,:2].copy().view("<f2").reshape(-1)
  assert np.isfinite(scales).all()
  if t==2:
   q=np.concatenate([(blocks[:,2:]&15).astype(np.int16)-8,(blocks[:,2:]>>4).astype(np.int16)-8],axis=1)
  else:q=blocks[:,2:].view("i1").astype(np.int16)
  sq=(q.astype(np.int32)**2).sum(axis=1,dtype=np.int64)
  total=0
  for s,w in zip(scales,sq):
   n0,d=float(s).as_integer_ratio();total+=(n0*n0*int(w))<<(48-2*(d.bit_length()-1))
  # Independent actual dequantized value sample, using f32 scale×integer products.
  for j in sorted(set([0,len(scales)//2,len(scales)-1])):
   x=(np.float32(scales[j])*q[j].astype(np.float32));visit=0
   for y in x:
    a,z=float(y).as_integer_ratio();visit+=(a*a)<<(48-2*(z.bit_length()-1))
   a,z=float(scales[j]).as_integer_ratio();assert visit==(a*a*int(sq[j]))<<(48-2*(z.bit_length()-1))
  rows.append(dict(file=path.name,name=name,type="q4_0" if t==2 else "q8_0",offset=off,bytes=ln,values=n,sha256=sha(raw),unit=-48,acc=hex(total)[2:],nan=0,inf=0))
def bf(path):
 b=path.read_bytes();ln=struct.unpack_from("<Q",b)[0];h=json.loads(b[8:8+ln]);base=8+ln;sources.append(dict(file=path.name,sha256=sha(b),bytes=len(b),tensor_count=len(h)-("__metadata__" in h)))
 for name,v in h.items():
  if name=="__metadata__" or v["dtype"]!="BF16":continue
  a,z=v["data_offsets"];raw=b[base+a:base+z];n=math.prod(v["shape"]);assert len(raw)==2*n
  u,c=np.unique(np.frombuffer(raw,dtype="<u2"),return_counts=True);v32=(u.astype(np.uint32)<<16).view(np.float32);total=nan=inf=0
  for x,count in zip(v32,c):
   x=float(x);count=int(count)
   if math.isnan(x):nan+=count;continue
   if math.isinf(x):inf+=count;continue
   i,d=x.as_integer_ratio();total+=(i*i*count)<<(266-2*(d.bit_length()-1))
  rows.append(dict(file=path.name,name=name,type="bf16",offset=base+a,bytes=len(raw),values=n,sha256=sha(raw),unit=-266,acc=hex(total)[2:],nan=nan,inf=inf))
for path in sorted((root/"1860"/"data").glob("*q[48]_0.gguf")):gguf(path)
for path in sorted((root/"1872"/"data").glob("*.safetensors")):bf(path)
assert len(sources)==4
out.write_text(json.dumps(dict(sources=sources,tensors=rows),indent=2)+"\n")
from collections import Counter
print(Counter(x["type"] for x in rows),sum(x["values"] for x in rows))
