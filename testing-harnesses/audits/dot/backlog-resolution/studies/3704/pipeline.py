"""Bounded inverse chain returning exact original bytes; private per-stage state."""
import sys,pathlib
sys.path.insert(0,str(pathlib.Path(__file__).resolve().parent.parent/'3700'))
from inverse import decode_prefix
class Delta:
 def __init__(self,d):
  assert 1<=d<=256
  self.h=bytearray(d);self.at=0
 def feed(self,p):
  out=bytearray(len(p));h=self.h;j=self.at
  for i,v in enumerate(p):
   v=(v+h[j])&255;h[j]=v;out[i]=v;j+=1
   if j==len(h):j=0
  self.at=j;return out
 def finish(self):return b''
class BCJ:
 def __init__(self,arch,start):
  assert start&3==0
  self.arch=arch;self.pos=start;self.carry=bytearray()
 def feed(self,p):
  self.carry.extend(p)
  n=decode_prefix(self.arch,self.carry,self.pos)
  out=bytes(self.carry[:n]);del self.carry[:n];self.pos=(self.pos+n)&0xffffffff
  assert len(self.carry)<4
  return out
 def finish(self):
  p=bytes(self.carry);self.carry.clear();return p
def inverse_chain(chain,data,step):
 stages=[Delta(v) if x=='delta' else BCJ('arm' if x=='arm' else 'ppc64',v) for x,v in reversed(chain)]
 out=bytearray()
 for at in range(0,len(data),step):
  p=data[at:at+step]
  for s in stages:p=s.feed(p)
  out.extend(p)
 for i,s in enumerate(stages):
  p=s.finish()
  for t in stages[i+1:]:p=t.feed(p)
  out.extend(p)
 return bytes(out)
