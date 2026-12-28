import hashlib,json,pathlib,struct,sys
L=1<<23;M=4096
class Reader:
 def __init__(self,raw):self.raw=raw;self.at=9
 def byte(self):
  assert self.at<len(self.raw);v=self.raw[self.at];self.at+=1;return v
 def peek(self):
  assert self.at<len(self.raw);return self.raw[self.at]
 def symbols(self,fn):
  s=self.byte();rle=0;seen=set()
  while True:
   assert s not in seen and 0<=s<256;seen.add(s);fn(s)
   if rle:
    rle-=1;s+=1
   elif s<255 and self.peek()==s+1:
    s=self.byte();rle=self.byte()
   else:s=self.byte()
   if s==0:break
 def table(self,order):
  freq=[0]*256
  def one(s):
   f=self.byte()
   if f>=128:f=((f&127)<<8)|self.byte()
   if not f and order:f=M
   assert 0<f<=M;freq[s]=f
  self.symbols(one);cum=[];lookup=[];x=0
  for s,f in enumerate(freq):
   cum.append(x);x+=f
   if f:lookup.extend([s]*f)
  assert x in (M-1,M)
  if x==M-1:lookup.append(lookup[-1])
  return freq,cum,lookup
def replay(raw,n):
 assert len(raw)>=25 and raw[0] in (0,1)
 order=raw[0];cn,un=struct.unpack_from('<II',raw,1);assert cn==len(raw)-9 and un==n
 r=Reader(raw);tables={}
 if order==0:tables[0]=r.table(0)
 else:r.symbols(lambda s:tables.__setitem__(s,r.table(1)))
 table_end=r.at;states=list(struct.unpack_from('<4I',raw,r.at));r.at+=16
 assert all(L<=x<1<<31 for x in states)
 out=bytearray(n);last=[0]*4
 def get(j,pos):
  f,c,lookup=tables[last[j] if order else 0];x=states[j];res=x&(M-1);s=lookup[res];out[pos]=s
  x=(x>>12)*f[s]+res-c[s]
  while x<L:x=(x<<8)|r.byte()
  states[j]=x;last[j]=s
 q=n//4
 if order==0:
  for i in range(n):get(i&3,i)
 else:
  for i in range(q):
   for j in range(4):get(j,i+j*q)
  for i in range(q*4,n):get(3,i)
 exact_input=(r.at==len(raw));end=states.copy();emit=bytearray()
 def put(j,pos,previous):
  f,c,_=tables[previous if order else 0];s=out[pos];freq=f[s];x=states[j]
  assert freq
  lim=((L>>12)<<8)*freq
  while x>=lim:emit.append(x&255);x>>=8
  x=(x//freq)*M+(x%freq)+c[s];states[j]=x
 if order==0:
  for i in range(n-1,-1,-1):put(i&3,i,0)
 else:
  for i in range(n-1,q*4-1,-1):put(3,i,out[i-1] if i>3*q else 0)
  for i in range(q-1,-1,-1):
   for j in range(3,-1,-1):p=i+j*q;put(j,p,out[p-1] if i else 0)
 rebuilt=raw[:table_end]+struct.pack('<4I',*states)+bytes(reversed(emit))
 return bytes(out),dict(order=order,table_bytes=table_end-9,terminal_states=end,consumed_all=exact_input,exact_replay=rebuilt==raw,replayed_size=len(rebuilt))
src=pathlib.Path(sys.argv[1]);reference=json.load(open(sys.argv[2]));out=[]
for x in reference['rows']:
 if x['method']!=4:continue
 b=(src/x['source']).read_bytes()[x['offset']:x['offset']+x['compressed']]
 try:
  decoded,receipt=replay(b,x['decoded']);assert hashlib.sha256(decoded).hexdigest()==x['plain_sha']
  out.append(dict(source=x['source'],offset=x['offset'],compressed=len(b),decoded=len(decoded),plain_sha=x['plain_sha'],**receipt))
 except Exception as e:out.append(dict(source=x['source'],offset=x['offset'],compressed=len(b),decoded=x['decoded'],error=type(e).__name__+': '+str(e)))
print(json.dumps(out,indent=2))
