from pathlib import Path
import sys,json,hashlib,struct,random,math,collections,importlib.util,gzip
import numpy as np
sys.path.insert(0,str(Path('studies/5245').resolve()))
from read import morton,route,geo,point,decode,source,req
class Reads:
 def __init__(self,root,cap):self.root=root;self.cap=cap;self.cache=collections.OrderedDict();self.charge=0;self.peak=0;self.calls=0;self.bytes=0;self.hits=0
 def size(self,p):return (self.root/p).stat().st_size
 def read(self,p,o,n):
  k=(p,o,n)
  if k in self.cache:
   self.hits+=1;self.cache.move_to_end(k);return self.cache[k]
  size=self.size(p);req(0<=o<=o+n<=size,'bounds')
  with (self.root/p).open('rb')as f:f.seek(o);b=f.read(n)
  req(len(b)==n,'short');self.calls+=1;self.bytes+=n;cost=n+len(p)+80
  if cost<=self.cap:
   while self.cache and self.charge+cost>self.cap:
    old,v=self.cache.popitem(last=False);self.charge-=len(v)+len(old[0])+80
   self.cache[k]=b;self.charge+=cost;self.peak=max(self.peak,self.charge)
  return b
class Reader:
 def __init__(self,root,cap):
  meta=json.loads((root/'info').read_text());s=meta['scales'][0];self.root=root/s['key'];self.r=Reads(self.root,cap)
  self.shape=tuple(s['size'])+(1,);self.chunk=tuple(s['chunk_sizes'][0]);self.block=tuple(s['compressed_segmentation_block_size']);self.grid=tuple((self.shape[i]+self.chunk[i]-1)//self.chunk[i]for i in range(3));self.off=s['voxel_offset'];self.sh=s['sharding'];self.dtype=np.dtype('<u4'if meta['data_type']=='uint32'else'<u8')
 def locate(self,g):
  cid=morton(g,self.grid);sh=self.sh;shifted=route(cid,sh);mini=shifted&((1<<sh['minishard_bits'])-1);sid=(shifted>>sh['minishard_bits'])&((1<<sh['shard_bits'])-1);name=f'{sid:0{(sh["shard_bits"]+3)//4}x}.shard';header=16<<sh['minishard_bits']
  if not(self.root/name).exists():return None
  a,z=struct.unpack('<QQ',self.r.read(name,mini*16,16));req(a<=z and z+header<=self.r.size(name)); 
  if a==z:return None
  raw=decode(self.r.read(name,header+a,z-a),sh['minishard_index_encoding']);req(len(raw)%24==0);n=len(raw)//24;rows=np.frombuffer(raw,dtype='<u8').reshape(3,n);previous=0;end=header
  for i in range(n):
   d,rel,l=(int(rows[j,i])for j in range(3));current=previous+d;start=end+rel;end=start+l;req((i==0 or d>0)and end<=self.r.size(name),'index')
   if current==cid:return name,start,l
   previous=current
  return None
 def read(self,pos):
  g=tuple(pos[i]//self.chunk[i]for i in range(3));found=self.locate(g)
  if found is None:return 0
  name,start,n=found;_,shape,_=geo(g,self.shape,self.chunk,self.off);local=tuple(pos[i]-g[i]*self.chunk[i]for i in range(3))
  if self.sh['data_encoding']=='gzip':
   raw=gzip.decompress(self.r.read(name,start,n));v,_=point(raw,shape,self.block,self.dtype,local);return v
  req(self.sh['data_encoding']=='raw');r=self.r
  def part(o,size):req(0<=o<=o+size<=n,'chunk-local range');return r.read(name,start+o,size)
  req(struct.unpack('<I',part(0,4))[0]==1,'channel pointer')
  grid=tuple((shape[i]+self.block[i]-1)//self.block[i]for i in range(3));c=tuple(local[i]//self.block[i]for i in range(3));l=tuple(local[i]%self.block[i]for i in range(3));i=c[0]+grid[0]*(c[1]+grid[1]*c[2]);u,v=struct.unpack('<II',part(4+8*i,8));lut=4*(u&0xffffff);width=u>>24;values=4*v;req(width in (0,1,2,4,8,16,32),'width')
  bit=width*(l[0]+self.block[0]*(l[1]+self.block[1]*l[2]));idx=0 if width==0 else (struct.unpack('<I',part(4+values+4*(bit//32),4))[0]>>(bit%32))&((1<<width)-1)
  return int.from_bytes(part(4+lut+self.dtype.itemsize*idx,self.dtype.itemsize),'little')
def main():
 root=Path(sys.argv[1]);reports=json.load(open('studies/5245/out/reference.json'));out=[]
 for report in reports:
  label=report['label'];expected=source('<u4'if label.startswith('u32')else'<u8');positions=[tuple(q['pos'])for q in report['queries']]
  rr=random.Random(5249);cluster=[(rr.randrange(3),rr.randrange(5),31+rr.randrange(7))for _ in range(96)];repeated=positions[:12]*8
  for kind,ps in [('official64',positions),('cluster96',cluster),('repeat96',repeated)]:
   for cap in (0,16<<10,64<<10):
    d=Reader(root/label,cap);values=[d.read(p)for p in ps];req(values==[int(expected[p+(0,)])for p in ps],('point exact',label,kind,cap))
    if kind=='official64':req(values==[q['value']for q in report['queries']],'official receipt')
    out.append(dict(label=label,kind=kind,points=len(ps),cache=cap,bytes=d.r.bytes,calls=d.r.calls,cache_hits=d.r.hits,peak_charged=d.r.peak,identity=sha(values),exact=True))
 print(json.dumps(out,indent=2,sort_keys=True))
def sha(values):return hashlib.sha256(b''.join(v.to_bytes(8,'little')for v in values)).hexdigest()
if __name__=='__main__':main()
