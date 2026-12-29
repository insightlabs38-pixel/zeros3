"""Independent bounded Mumbling v1/PFOR reference based on public Iceberg spec."""
import struct
MAX=2097152
def pack(a,b):
 out=bytearray();v=n=0
 for x in a:
  assert 0<=x<(1<<b)
  v=(v<<b)|x;n+=b
  while n>=8:n-=8;out.append((v>>n)&255);v&=(1<<n)-1
 if n:out.append(v<<(8-n))
 return bytes(out)
def unpack(buf,n,b):
 need=(n*b+7)//8
 if len(buf)!=need:raise ValueError("bit array length")
 if b==0:return [0]*n
 v=bits=0;a=[]
 for x in buf:
  v=(v<<8)|x;bits+=8
  while bits>=b and len(a)<n:
   bits-=b;a.append((v>>bits)&((1<<b)-1));v&=(1<<bits)-1
 if len(a)!=n or v:raise ValueError("bit padding")
 return a
def pfor_encode(a):
 out=bytearray()
 for start in range(0,len(a),256):
  block=a[start:start+256];m=min(block);v=[x-m for x in block];mx=max(v).bit_length()
  costs=[]
  for b in range(mx+1):
   e=sum(x>=1<<b for x in v);b2=mx-b
   if e>255:continue
   costs.append(((len(v)*b+7)//8+e+(e*b2+7)//8,-b,e,b2))
  _,nb,e,b2=min(costs);b=-nb
  exceptions=[(i,x>>b) for i,x in enumerate(v) if x>=1<<b]
  assert len(exceptions)==e
  out+=bytes([b|(b2<<4),e,m])+pack([x&((1<<b)-1) for x in v],b)+bytes(i for i,_ in exceptions)+pack([x for _,x in exceptions],b2)
 return bytes(out)
def pfor_decode(data,n):
 a=[];off=0
 while len(a)<n:
  count=min(256,n-len(a))
  if off+3>len(data):raise ValueError("header")
  h,e,m=data[off:off+3];off+=3;b=h&15;b2=h>>4
  if b>8 or b2>8-b or e>count or (not b2 and e) or (b2 and not e):raise ValueError("width")
  k=(count*b+7)//8;v=unpack(data[off:off+k],count,b);off+=k
  idx=data[off:off+e];off+=e
  if len(idx)!=e or len(set(idx))!=e or any(i>=count for i in idx):raise ValueError("exception indices")
  k=(e*b2+7)//8;exc=unpack(data[off:off+k],e,b2);off+=k
  for i,x in zip(idx,exc):
   if not x:raise ValueError("zero exception")
   v[i]|=x<<b
  if any(x+m>255 for x in v):raise ValueError("value overflow")
  a.extend(x+m for x in v)
 return a,off
def encode(pos):
 if not pos:return bytes([1,0,0,0,0,0])
 assert pos==sorted(set(pos)) and pos[0]>=0 and pos[-1]<MAX
 n=pos[-1]//256+1;containers=[[] for _ in range(n)]
 for i in pos:containers[i//256].append(i%256)
 desc=[];body=bytearray()
 for a in containers:
  if len(a)<32:desc.append(len(a));body+=bytes(a)
  else:
   desc.append(32);b=bytearray(32)
   for i in a:b[i//8]|=128>>(i%8)
   body+=b
 return bytes([1])+len(pos).to_bytes(3,'little')+n.to_bytes(2,'little')+pfor_encode(desc)+body
def decode(data):
 if len(data)<6 or data[0]!=1:raise ValueError("format")
 card=int.from_bytes(data[1:4],'little');n=int.from_bytes(data[4:6],'little')
 if n>8192 or card>n*256:raise ValueError("bounds")
 a,off=pfor_decode(data[6:],n);off+=6;result=[]
 for i,x in enumerate(a):
  if x>=64:raise ValueError("reserved descriptor")
  size=32 if x&32 else x
  b=data[off:off+size];off+=size
  if len(b)!=size:raise ValueError("container truncation")
  if x&32:
   pos=[j for j in range(256) if b[j//8]&(128>>(j%8))]
   if len(pos)<32:raise ValueError("noncanonical dense")
  else:
   pos=list(b)
   if pos!=sorted(set(pos)):raise ValueError("sparse ordering")
  result.extend(i*256+j for j in pos)
 if off!=len(data) or len(result)!=card:raise ValueError("trailing/cardinality")
 return result
if __name__=='__main__':
 for text,ex in [('000000',[0]*256),('000005',[5]*51),('8002000407fffe',[0,0,0,0,255,0,0,254]),('02000618',[6,7,8]),('3201060901e0',[6,34,8,7])]:
  b=bytes.fromhex(text);a,n=pfor_decode(b,len(ex));assert a==ex and n==len(b)
