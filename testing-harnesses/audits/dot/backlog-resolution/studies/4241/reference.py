# Independently specification-derived LAZ R1 §§9–11 encoding.
import hashlib,json,pathlib,struct,sys
sys.path.insert(0,str(pathlib.Path(__file__).resolve().parents[1]/'4237'))
from reference import Model,Bit,Int32,decode,MASK
class Encoder:
 def __init__(self):self.base=0;self.length=MASK;self.data=bytearray();self.carries=0
 def add(self,x):
  z=self.base+x;self.base=z&MASK
  if z>MASK:
   self.carries+=1;i=len(self.data)-1
   while i>=0 and self.data[i]==255:self.data[i]=0;i-=1
   if i<0:raise ValueError('carry outside interval')
   self.data[i]+=1
 def renorm(self):
  while self.length<1<<24:
   self.data.append(self.base>>24);self.base=(self.base<<8)&MASK;self.length<<=8
 def take(self,lo,hi):
  assert 0<=lo<hi<=self.length
  self.add(lo);self.length=hi-lo;self.renorm()
 def raw(self,k,v):
  if k>19:self.raw(16,v&65535);self.raw(k-16,v>>16);return
  assert 0<=v<1<<k;span=self.length>>k;self.take(span*v,span*(v+1))
 def symbol(self,m,k):
  scale=self.length>>15;a=m.distribution[k]*scale;b=m.distribution[k+1]*scale if k+1<len(m.distribution) else self.length
  self.take(a,b);m.count[k]+=1;m.left-=1
  if not m.left:m.rebuild();m.cycle=min(8*(len(m.count)+6),m.cycle*5//4);m.left=m.cycle
 def bit(self,m,k):
  split=m.p*(self.length>>13)
  if k:self.take(split,self.length)
  else:self.take(0,split);m.zeros+=1
  m.left-=1
  if not m.left:
   m.total+=m.cycle
   if m.total>8192:
    m.total=(m.total+1)//2;m.zeros=(m.zeros+1)//2
    if m.zeros==m.total:m.total+=1
   m.p=(((1<<31)//m.total)*m.zeros)>>18;m.cycle=min(64,m.cycle*5//4);m.left=m.cycle
 def integer(self,m,c,prev,cur):
  d=(cur-prev)&MASK
  if d>=1<<31:d-=1<<32
  k=(-d if d<=0 else d-1).bit_length();self.symbol(m.k[c],k)
  if k==32:return
  if k==0:self.bit(m.correct[0],d);return
  a=d-1 if d>0 else d+(1<<k)-1
  if k<=8:self.symbol(m.correct[k],a)
  else:
   self.symbol(m.correct[k],a>>(k-8));self.raw(k-8,a&((1<<(k-8))-1))
 def finish(self):
  one=self.length>1<<25
  self.add(1<<(24 if one else 23));self.length=1<<(23 if one else 15);self.renorm();self.data.extend(bytes(3 if one else 2))
  return bytes(self.data)
def encode(rows,adaptive):
 head=struct.pack('<II',0,len(rows))
 if not rows:return head,0
 enc=Encoder();m=Int32(0);prevpts=prevsize=0
 for pts,size in rows:
  if adaptive:enc.integer(m,0,prevpts,pts);prevpts=pts
  enc.integer(m,1,prevsize,size);prevsize=size
 return head+enc.finish(),enc.carries
def sha(b):return hashlib.sha256(b).hexdigest()
if __name__=="__main__":
 roots=list(map(pathlib.Path,sys.argv[1:5]));files=json.loads(pathlib.Path('studies/4235/out/result.json').read_text());controls=json.loads(pathlib.Path('studies/4237/out/controlled.json').read_text())
 out=[]
 for f in files:
  raw=(roots[f['root']]/f['source']).read_bytes();assert sha(raw)==f['sourceSHA'];a=f['nominalChunk'] in (0,MASK)
  rows=[(x['points'] if a else 0,x['bytes']) for x in f['rows']];expected,used=decode(raw[f['tableOffset']:],a,0);assert rows==expected
  b,c=encode(rows,a);assert b==raw[f['tableOffset']:f['tableOffset']+used],(f['source'],sha(b),used,len(b))
  out.append(dict(name=f['source'],actual=True,adaptive=a,count=len(rows),bytes=len(b),sha=sha(b),carry=c))
 for f in controls:
  raw=(roots[3]/(f['label']+'.bin')).read_bytes();assert sha(raw)==f['sha'];rows,used=decode(raw,f['adaptive'],0);assert used==len(raw)
  b,c=encode(rows,f['adaptive']);assert b==raw,(f['label'],len(b),len(raw),sha(b))
  out.append(dict(name=f['label'],actual=False,adaptive=f['adaptive'],count=len(rows),bytes=len(b),sha=sha(b),carry=c))
 assert encode([],True)[0]==bytes(8)
 print(json.dumps(out,separators=(',',':')))
