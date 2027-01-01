from pathlib import Path
import importlib.util,json,gzip,itertools,math,bisect,hashlib
from collections import OrderedDict
import numpy as np
spec=importlib.util.spec_from_file_location('bgzf',Path('studies/5272/reference.py'));m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m)
class Cache:
 def __init__(self,idx,cap,representation,policy):
  self.idx=idx;self.cap=cap;self.rep=representation;self.policy=policy;self.cache=OrderedDict();self.size=0;self.peak=0;self.stats=dict(encoded=0,decoded=0,reads=0,hits=0,evictions=0,admissions=0)
 def clear(self):self.cache.clear();self.size=0
 def block(self,k):
  c=self.cache.get(k)
  if c is not None:
   self.stats['hits']+=1;self.cache.move_to_end(k)
   if self.rep=='encoded':
    a=gzip.decompress(c);self.stats['decoded']+=len(a);return a
   return c
  r=self.idx.rows[k]
  with self.idx.p.open('rb',buffering=0)as f:f.seek(r['coff']);b=f.read(r['csize'])
  m.req(m.sha(b)==r['sha256'],'same source block');a=gzip.decompress(b);m.req(len(a)==r['usize'],'decoded member length');self.stats['encoded']+=len(b);self.stats['decoded']+=len(a);self.stats['reads']+=1
  item=b if self.rep=='encoded'else a;cost=len(item)+64
  if cost<=self.cap and (self.policy!='freeze'or self.size+cost<=self.cap):
   while self.size+cost>self.cap:
    _,prev=self.cache.popitem(last=False);self.size-=len(prev)+64;self.stats['evictions']+=1
   self.cache[k]=item;self.size+=cost;self.peak=max(self.peak,self.size);self.stats['admissions']+=1
  return a
 def read(self,o,n):
  end=o+n;out=bytearray()
  while o<end:
   k=bisect.bisect_right(self.idx.starts,o)-1;r=self.idx.rows[k];a=self.block(k);q=min(end,r['uoff']+r['usize']);m.req(q>o,'progress');out.extend(a[o-r['uoff']:q-r['uoff']]);o=q
  return bytes(out)
def select(c,x,q):
 dtype=np.dtype(x['dtype']);shape=x['shape'];lo,hi=q['lo'],q['hi'];out=np.zeros(tuple(h-l for l,h in zip(lo,hi)),dtype=dtype);strides=[math.prod(shape[:i])for i in range(len(shape))];w=dtype.itemsize
 for tail in itertools.product(*(range(lo[i],hi[i])for i in range(1,len(shape)))):
  o=x['offset']+w*(lo[0]+sum(tail[i-1]*strides[i]for i in range(1,len(shape))));b=c.read(o,w*(hi[0]-lo[0]));out[(slice(None),)+tuple(tail[i-1]-lo[i]for i in range(1,len(shape)))]=np.frombuffer(b,dtype=dtype)
 m.req(m.sha(m.canon(out))==q['raw_sha'],'raw selection');scaled=out if x['slope']==1 and x['inter']==0 else out.astype('f8')*x['slope']+x['inter'];m.req(m.sha(m.canon(scaled))==q['scaled_value_sha'],'scaled selection')
def main():
 src=Path('/tmp/zs-bgzf-nifti5272-restored');rows=json.load(open('studies/5272/out/producer.json'));res=[]
 for x in rows:
  idx=m.Index(src/x['label']);m.req(idx.wire_sha==x['bgzf_sha']and idx.raw_sha==x['plain_sha'],'whole identity');arms=[]
  for cap in (64<<10,128<<10,256<<10,512<<10,1024<<10):
   for rep in ('decoded','encoded'):
    for policy in ('query','lru','freeze'):
     c=Cache(idx,cap,rep,policy)
     for q in x['queries']:
      if policy=='query':c.clear()
      select(c,x,q)
     m.req(c.peak<=cap,'charge');arms.append(dict(cap=cap,representation=rep,policy=policy,peak=c.peak,**c.stats))
  res.append(dict(label=x['label'],queries=len(x['queries']),arms=arms,exact=True))
 print(json.dumps(res,indent=2,sort_keys=True))
if __name__=='__main__':main()
