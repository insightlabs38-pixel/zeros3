# Specification-derived scalar arithmetic decoder, OGC LAZ 1.4 R1 §§9,10,11.
# No LASzip implementation source incorporated. Producer lazrs is independent.
import bisect,hashlib,io,json,pathlib,struct,sys
import lazrs
MASK=(1<<32)-1
class Stream:
 def __init__(self,b):
  if len(b)<4:raise ValueError('initial bytes')
  self.data=b;self.pos=4;self.length=MASK;self.value=int.from_bytes(b[:4],'big')
 def renorm(self):
  if not 0<=self.value<self.length:raise ValueError('interval')
  while self.length<1<<24:
   if self.pos>=len(self.data):raise ValueError('short stream')
   self.length<<=8;self.value=(self.value<<8)|self.data[self.pos];self.pos+=1
 def take(self,low,high):
  if not 0<=low<=self.value<high<=self.length:raise ValueError('interval bounds')
  self.value-=low;self.length=high-low;self.renorm()
 def raw(self,k):
  if k>19:return self.raw(16)+(self.raw(k-16)<<16)
  span=self.length>>k;val=self.value//span
  if val>=1<<k:raise ValueError('raw range')
  self.take(span*val,span*(val+1));return val
class Model:
 def __init__(self,n,roundup):
  self.count=[1]*n;self.cycle=(n+6+roundup)//2;self.left=self.cycle;self.distribution=[];self.rebuild()
 def rebuild(self):
  if sum(self.count)>32768:self.count=[(c+1)//2 for c in self.count]
  scale=(1<<31)//sum(self.count);total=0;self.distribution=[]
  for x in self.count:self.distribution.append((scale*total)>>16);total+=x
 def decode(self,s):
  scale=s.length>>15;val=s.value//scale;k=bisect.bisect_right(self.distribution,val)-1
  lo=self.distribution[k]*scale;hi=self.distribution[k+1]*scale if k+1<len(self.distribution) else s.length
  s.take(lo,hi);self.count[k]+=1;self.left-=1
  if not self.left:self.rebuild();self.cycle=min(8*(len(self.count)+6),self.cycle*5//4);self.left=self.cycle
  return k
class Bit:
 def __init__(self):self.zeros=1;self.total=2;self.p=4096;self.cycle=4;self.left=4
 def decode(self,s):
  split=self.p*(s.length>>13);k=int(s.value>=split)
  if k:s.take(split,s.length)
  else:s.take(0,split);self.zeros+=1
  self.left-=1
  if not self.left:
   self.total+=self.cycle
   if self.total>8192:
    self.total=(self.total+1)//2;self.zeros=(self.zeros+1)//2
    if self.zeros==self.total:self.total+=1
   self.p=(((1<<31)//self.total)*self.zeros)>>18
   self.cycle=min(64,self.cycle*5//4);self.left=self.cycle
  return k
class Int32:
 def __init__(self,roundup):
  self.k=[Model(33,roundup),Model(33,roundup)];self.correct=[Bit()]+[Model(1<<min(8,k),roundup) for k in range(1,32)]
 def decode(self,s,context,prev):
  k=self.k[context].decode(s)
  if k==32:return (prev+(1<<31))&MASK
  if k==0:return (prev+self.correct[0].decode(s))&MASK
  c=self.correct[k].decode(s)
  if k>8:c=(c<<(k-8))|s.raw(k-8)
  diff=c+1 if c>=1<<(k-1) else c-((1<<k)-1)
  return (prev+diff)&MASK
def decode(table,adaptive,roundup):
 version,count=struct.unpack_from('<II',table);assert version==0 and count<=200000
 if count==0:return [],8
 s=Stream(table[8:]);coder=Int32(roundup);size=pts=0;result=[]
 for i in range(count):
  if adaptive:pts=coder.decode(s,0,pts)
  size=coder.decode(s,1,size);result.append((pts,size))
 return result,s.pos+8
def sha(b):return hashlib.sha256(b).hexdigest()
if __name__=="__main__":
 roots=list(map(pathlib.Path,sys.argv[1:4]));fs=json.loads(pathlib.Path('studies/4235/out/result.json').read_text());rows=[]
 for f in fs:
  p=roots[f['root']]/f['source'];b=p.read_bytes();assert sha(b)==f['sourceSHA'];t=f['tableOffset'];data=b[t:]
  expected=[(r['points'] if f['nominalChunk'] in (0,MASK) else 0,r['bytes']) for r in f['rows']];arms=[]
  for mode in (0,1):
   try:
    result,consumed=decode(data,f['nominalChunk'] in (0,MASK),mode)
    equal=result==expected;arms.append(dict(roundup=mode,exact=equal,consumed=consumed,firstMismatch=next((i for i,(a,c) in enumerate(zip(result,expected)) if a!=c),None)))
   except (AssertionError,ValueError,IndexError,struct.error) as e:arms.append(dict(roundup=mode,exact=False,error=str(e)))
  rows.append(dict(source=f['source'],sourceSHA=f['sourceSHA'],root=f['root'],count=f['chunkCount'],adaptive=f['nominalChunk'] in (0,MASK),arms=arms))
 print(json.dumps(rows,separators=(',',':')))
