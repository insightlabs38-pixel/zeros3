import json,random,struct,hashlib
WIDTH=list(range(1,25))+[26,28,30,32,40,48,56,64]
rng=random.Random(4079);out=[]
def enc(v):
 b=bytearray()
 while v>=128:b.append((v&127)|128);v>>=7
 b.append(v);return bytes(b)
def zig(v):return (v<<1)^(v>>63)
def un(v):return (v>>1)^-(v&1)
def p(vals,w):
 v=0
 for q in vals:assert 0<=q<1<<w;v=(v<<w)|q
 n=len(vals)*w;return (v<<(-n%8)).to_bytes((n+7)//8,'big')
def hdr(k,w,n):return bytes([(k<<6)|(w<<1)|((n-1)>>8),(n-1)&255])
def add(k,version,b,vals):
 assert all(-(1<<63)<=v<1<<63 for v in vals)
 out.append({'kind':k,'version':version,'wire':b.hex(),'count':len(vals),'sha':hashlib.sha256(b''.join(struct.pack('<q',v)for v in vals)).hexdigest()})
for c,w in enumerate(WIDTH):
 for n in (1,2,7,31,512):
  vals=[rng.getrandbits(w)for _ in range(n)];vals[0]=(1<<w)-1
  add('direct',2,hdr(1,c,n)+p(vals,w),[un(v)for v in vals])
for w in range(1,9):
 for n in (3,10):
  u=(1<<(8*w))-1;add('short',2,bytes([((w-1)<<3)|(n-3)])+u.to_bytes(w,'big'),[un(u)]*n)
for d in (-17,-1,0,1,31):
 for n in (2,3,512):
  a=-(1<<60) if d>=0 else 1<<60
  add('fixed-delta',2,hdr(3,0,n)+enc(zig(a))+enc(zig(d)),[a+d*i for i in range(n)])
for c in range(1,24):
 w=WIDTH[c]
 for sign in (-1,1):
  n=31;a=0;d=sign*3;u=[rng.getrandbits(w)for _ in range(n-2)];v=[a,a+d]
  for q in u:v.append(v[-1]+sign*q)
  add('variable-delta',2,hdr(3,c,n)+enc(zig(a))+enc(zig(d))+p(u,w),v)
# Patched-base positive and negative bases; explicit long gap extension, MSB
# sign-magnitude and closest supported packing width.
for base in (-1000,1000):
 for w,pw,gw in ((3,5,8),(8,16,8),(24,8,8),(30,16,8)):
  n=512;raw=[rng.getrandbits(w)for _ in range(n)];positions=[0,257,511];high=[1,(1<<pw)-1,2];patch=[];prev=0
  for at,h in zip(positions,high):
   gap=at-prev
   while gap>255:patch.append(255<<pw);gap-=255
   patch.append((gap<<pw)|h);prev=at
  bw=2;bv=abs(base)|((1<<(8*bw-1))if base<0 else 0);fw=next(x for x in WIDTH if x>=pw+gw)
  wire=hdr(2,WIDTH.index(w),n)+bytes([((bw-1)<<5)|WIDTH.index(pw),((gw-1)<<5)|len(patch)])+bv.to_bytes(bw,'big')+p(raw,w)+p(patch,fw);vals=raw[:]
  for at,h in zip(positions,high):vals[at]|=h<<w
  add('patched',2,wire,[base+x for x in vals])
for d in (-128,-1,0,1,127):
 for n in (3,130):
  a=-10000;add('v1-run',0,bytes([n-3,d&255])+enc(zig(a)),[a+i*d for i in range(n)])
for n in (1,128):
 v=[un(rng.getrandbits(64))for _ in range(n)];v[0]=-(1<<63);add('v1-literal',0,bytes([256-n])+b''.join(enc(zig(a))for a in v),v)
print(json.dumps(out,sort_keys=True,separators=(',',':')))
