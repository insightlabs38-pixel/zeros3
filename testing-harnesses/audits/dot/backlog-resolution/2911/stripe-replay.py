import hashlib,json,pathlib,struct,sys
L=32768;M=4096
class R:
 def __init__(self,b,at=0):self.b=b;self.at=at
 def take(self,n):
  assert n>=0 and self.at+n<=len(self.b);p=self.b[self.at:self.at+n];self.at+=n;return p
 def u8(self):return self.take(1)[0]
 def var(self):
  x=0
  for _ in range(5):
   b=self.u8();x=(x<<7)|(b&127)
   if b<128:assert x<1<<32;return x
  raise ValueError("uint7")
 def alphabet(self):
  x=self.u8();a=[];run=0
  while True:
   assert x not in a and x<256;a.append(x)
   if run:run-=1;x+=1
   elif x<255 and self.b[self.at]==x+1:x=self.u8();run=self.u8()
   else:x=self.u8()
   if x==0:return a
def core(raw,n):
 r=R(raw,1);a=r.alphabet();f=[0]*256
 for x in a:f[x]=r.var()
 total=sum(f);assert total and total<=M and total&(total-1)==0
 f=[x*(M//total) for x in f];c=[];lookup=[];a=0
 for s,x in enumerate(f):c.append(a);lookup.extend([s]*x);a+=x
 prefix=r.at;states=list(struct.unpack('<4I',r.take(16)));out=bytearray()
 for i in range(n):
  j=i&3;x=states[j];res=x&4095;s=lookup[res];out.append(s);x=(x>>12)*f[s]+res-c[s]
  if x<L:x=(x<<16)|struct.unpack('<H',r.take(2))[0]
  states[j]=x
 assert states==[L]*4 and r.at==len(raw)
 emitted=[]
 for i in range(n-1,-1,-1):
  j=i&3;s=out[i];x=states[j];freq=f[s];lim=((L>>12)<<16)*freq
  while x>=lim:emitted.append(x&65535);x>>=16
  states[j]=(x//freq)*M+(x%freq)+c[s]
 return bytes(out),raw[:prefix]+struct.pack('<4I',*states)+b''.join(struct.pack('<H',x) for x in reversed(emitted)),prefix-1
def stripe(raw,n):
 r=R(raw);flags=r.u8();assert flags&8 and not flags&16
 assert r.var()==n;N=r.u8();assert N>0
 lengths=[r.var() for _ in range(N)];prefix=raw[:r.at];stripes=[];wire=[];receipt=[]
 for i,nn in enumerate(lengths):
  q=r.take(nn);expected=n//N+(i<n%N)
  if q[0]==0x10:d,w,t=core(q,expected)
  elif q[0]==0x30:d=q[1:];assert len(d)==expected;w=q;t=0
  else:raise ValueError("scope subprofile")
  assert w==q;stripes.append(d);wire.append(w);receipt.append(dict(flags=q[0],wire=nn,decoded=expected,table=t))
 assert r.at==len(raw)
 out=bytes(stripes[i%N][i//N] for i in range(n));rebuilt=prefix+b''.join(wire)
 return out,dict(stripes=receipt,outer_metadata=len(prefix),exact_replay=rebuilt==raw)
src=pathlib.Path(sys.argv[1]);ref=json.load(open(sys.argv[2]));out=[]
for x in ref['rows']:
 if x['method']!=5 or not x['profile']&8:continue
 raw=(src/x['source']).read_bytes()[x['offset']:x['offset']+x['compressed']]
 p,r=stripe(raw,x['decoded']);assert hashlib.sha256(p).hexdigest()==x['plain_sha'];out.append(dict(source=x['source'],offset=x['offset'],compressed=len(raw),decoded=len(p),plain_sha=x['plain_sha'],**r))
print(json.dumps(out,indent=2))
