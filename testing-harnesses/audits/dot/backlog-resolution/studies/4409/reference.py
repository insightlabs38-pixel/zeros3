"""Independent CCSDS 121.0-B-3 unsigned adaptive entropy read and source recipe."""
import pathlib,sys,json,hashlib,math,collections,numpy as np
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest()
class Bits:
 def __init__(self,b):self.b=b;self.at=0
 def read(self,n):
  assert n>=0 and self.at+n<=len(self.b)*8
  x=0
  while n:
   k=min(n,8-self.at%8);x=(x<<k)|((self.b[self.at//8]>>(8-self.at%8-k))&((1<<k)-1));self.at+=k;n-=k
  return x
 def unary(self):
  n=0
  while self.read(1)==0:n+=1
  return n
class Writer:
 def __init__(self):self.a=bytearray();self.tmp=0;self.n=0
 def put(self,x,n):
  assert 0<=x<1<<n
  while n:
   k=min(n,8-self.n);n-=k;self.tmp=(self.tmp<<k)|((x>>n)&((1<<k)-1));self.n+=k
   if self.n==8:self.a.append(self.tmp);self.tmp=0;self.n=0
 def unary(self,n):
  while n>=32:self.put(0,32);n-=32
  self.put(1,n+1)
 def finish(self):
  if self.n:self.put(0,8-self.n)
  return bytes(self.a)
def inverse(prev,d,limit):
 theta=min(prev,limit-prev)
 if (d+1)//2<=theta:return prev+d//2 if d%2==0 else prev-(d+1)//2
 return limit-d if prev>limit//2 else d
def forward(prev,cur,limit):
 delta=cur-prev;theta=min(prev,limit-prev)
 if abs(delta)<=theta:return 2*delta if delta>=0 else -2*delta-1
 return limit-cur if prev>limit//2 else cur
def decode(b,width,block,rsi,count):
 idbits=3 if width<=8 else 4 if width<=16 else 5;rawid=(1<<idbits)-1;limit=(1<<width)-1;blocks=(count+block-1)//block
 rd=Bits(b);out=[];recipe=[];prev=0;i=0
 while i<blocks:
  code=rd.read(idbits);first=i%rsi==0;start=len(out);low=-1;run=1;reference=None
  if code==0:
   low=rd.read(1)
   if first:reference=rd.read(width)
   if low==0:
    fs=rd.unary();run=fs+1
    if run==5:run=min(rsi-i%rsi,64-(i%rsi)%64)
    elif run>5:run-=1
    assert (i+run<=blocks or fs==4) and i%rsi+run<=rsi,(i,run,blocks)
    mapped=[0]*(run*block-(1 if first else 0));recipe.append([code,low,fs])
   else:
    mapped=[]
    for j in range(block//2):
     g=rd.unary();s=(math.isqrt(8*g+1)-1)//2;y=g-s*(s+1)//2;x=s-y
     if first and j==0:assert x==0;mapped.append(y)
     else:mapped.extend((x,y))
    recipe.append([code,low,0])
  elif code==rawid:
   mapped=[rd.read(width) for j in range(block)]
   if first:reference=mapped.pop(0)
   recipe.append([code,-1,0])
  else:
   k=code-1;n=block-int(first)
   if first:reference=rd.read(width)
   fs=[rd.unary() for _ in range(n)];mapped=[(x<<k)|rd.read(k) for x in fs];recipe.append([code,-1,0])
  if first:assert reference is not None;prev=reference;out.append(prev)
  for d in mapped:
   assert 0<=d<=limit
   prev=inverse(prev,d,limit);assert 0<=prev<=limit;out.append(prev)
  assert len(out)-start==run*block
  i+=run
 tail=len(b)*8-rd.at;assert 0<=tail<8 and rd.read(tail)==0,(tail,rd.at,len(b))
 return out,recipe
def encode(values,recipe,width,block,rsi):
 idbits=3 if width<=8 else 4 if width<=16 else 5;rawid=(1<<idbits)-1;limit=(1<<width)-1;wr=Writer();prev=0;i=0
 for code,low,fs in recipe:
  first=i%rsi==0;run=1
  if code==0 and low==0:
   run=fs+1
   if run==5:run=min(rsi-i%rsi,64-(i%rsi)%64)
   elif run>5:run-=1
  seq=values[i*block:(i+run)*block];assert len(seq)==run*block
  if first:ref=seq[0];prev=ref;seq=seq[1:]
  mapped=[]
  for x in seq: d=forward(prev,x,limit);assert inverse(prev,d,limit)==x;mapped.append(d);prev=x
  wr.put(code,idbits)
  if code==0:
   wr.put(low,1)
   if first:wr.put(ref,width)
   if low==0:assert not any(mapped);wr.unary(fs)
   else:
    if first:mapped.insert(0,0)
    for j in range(0,len(mapped),2):x,y=mapped[j:j+2];s=x+y;wr.unary(s*(s+1)//2+y)
  elif code==rawid:
   if first:wr.put(ref,width)
   for d in mapped:wr.put(d,width)
  else:
   if first:wr.put(ref,width)
   k=code-1
   for d in mapped:wr.unary(d>>k)
   for d in mapped:wr.put(d&((1<<k)-1),k)
  i+=run
 assert i*block==len(values);return wr.finish()
rows=[]
for q in json.load(open('studies/4408/out/result.json'))['rows']:
 b=(root/q['file']).read_bytes();assert sha(b)==q['sourceSHA'];wire=b[q['wireOffset']:q['wireOffset']+q['wireBytes']];assert sha(wire)==q['wireSHA']
 x,recipe=decode(wire,q['width'],q['block'],q['rsi'],q['count']);assert sha(np.asarray(x[:q['count']],dtype='>u4').tobytes())==q['codeSHA'],q['file'];again=encode(x,recipe,q['width'],q['block'],q['rsi']);assert again==wire,q['file']
 tail=x[q['count']:];rows.append(dict(file=q['file'],count=q['count'],width=q['width'],block=q['block'],rsi=q['rsi'],wireBytes=len(wire),wireSHA=q['wireSHA'],recipe=recipe,recipeEntries=len(recipe),tail=tail,tailAllRepeat=all(v==x[q['count']-1] for v in tail),modes=dict(collections.Counter(f'{r[0]}/{r[1]}' for r in recipe))));print(q['file'],len(recipe),len(tail),file=sys.stderr,flush=True)
print(json.dumps({'rows':rows,'samples':sum(r['count'] for r in rows),'wireBytes':sum(r['wireBytes'] for r in rows),'recipeEntries':sum(r['recipeEntries'] for r in rows)},separators=(',',':')))
