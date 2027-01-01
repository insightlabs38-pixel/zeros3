from pathlib import Path
import sys,json,hashlib,gzip,io,itertools,struct,random,math
import numpy as np
import tensorstore as ts
from produce import source,sha
def req(v,msg='format'):
 if not v:raise ValueError(msg)
def morton(g,grid):
 widths=[(x-1).bit_length()for x in grid];code=0;dst=0
 for level in range(max(widths)):
  for axis,w in enumerate(widths):
   if level<w:code|=((g[axis]>>level)&1)<<dst;dst+=1
 return code
def geo(g,shape,chunk,off):
 start=[g[i]*chunk[i]for i in range(3)];end=[min(shape[i],start[i]+chunk[i])for i in range(3)]
 return tuple(slice(start[i],end[i])for i in range(3))+(slice(None),),tuple(end[i]-start[i]for i in range(3))+(shape[3],), '_'.join(f'{start[i]+off[i]}-{end[i]+off[i]}'for i in range(3))
def decode(b,codec):
 if codec=='raw':return b
 req(codec=='gzip','codec');return gzip.decompress(b)
class DB:
 def __init__(self,path):
  self.root=path;self.info=json.loads((path/'info').read_text());s=self.info['scales'][0]
  req(self.info['data_type']=='uint16' and self.info['num_channels']==2 and s['encoding']=='raw' and len(s['chunk_sizes'])==1)
  self.shape=tuple(s['size'])+(2,);self.chunk=tuple(s['chunk_sizes'][0]);self.off=s['voxel_offset'];self.path=path/s['key'];self.sh=s.get('sharding');self.grid=tuple((self.shape[i]+self.chunk[i]-1)//self.chunk[i]for i in range(3));self.coords=list(itertools.product(*(range(n)for n in self.grid)));self.ids={morton(g,self.grid):g for g in self.coords}
  req(len(self.ids)==len(self.coords),'compressed Morton uniqueness');self.map={};self.index={};self.sizes={}
  if self.sh is None:return
  sh=self.sh;req(sh['hash']=='identity' and sh['@type']=='neuroglancer_uint64_sharded_v1');bits=sh['minishard_bits'];n=1<<bits;header=n*16
  for p in sorted(self.path.glob('*.shard')):
   sid=int(p.stem,16);b=p.read_bytes();self.sizes[p.name]=len(b);req(len(b)>=header);spans=[(0,header)]
   for mini in range(n):
    a,z=struct.unpack_from('<QQ',b,mini*16);req(a<=z and header+z<=len(b),'index bounds')
    if a==z:continue
    spans.append((header+a,header+z));raw=decode(b[header+a:header+z],sh['minishard_index_encoding']);req(len(raw)%24==0 and raw,'minishard length')
    ar=np.frombuffer(raw,dtype='<u8').reshape(3,-1);ids=ar[0].tolist();starts=ar[1].tolist();sizes=ar[2].tolist();lastID=0;end=header
    for j,(delta,rel,size)in enumerate(zip(ids,starts,sizes)):
     cid=lastID+delta;start=end+rel;end=start+size
     req((j==0 or delta>0)and cid in self.ids and cid not in self.map and size>0 and end<=len(b),'chunk index')
     shifted=cid>>sh['preshift_bits'];req((shifted&(n-1))==mini and ((shifted>>bits)&((1<<sh['shard_bits'])-1))==sid,'route')
     self.map[cid]=(p.name,start,size,mini);lastID=cid;spans.append((start,end))
    self.index[(p.name,mini)]=(header+a,z-a)
   for (_,z),(a,_)in zip(sorted(spans),sorted(spans)[1:]):req(z<=a,'overlapping metadata/data')
 def read(self,g,trace):
  sl,shape,name=geo(g,self.shape,self.chunk,self.off);cid=morton(g,self.grid)
  if self.sh is None:
   p=self.path/name
   if not p.exists():return np.zeros(shape,dtype='<u2')
   raw=p.read_bytes();trace['whole'].add(name);trace['ranges'].add((name,0,len(raw)));self.sizes[name]=len(raw)
  else:
   sh=self.sh;bits=sh['minishard_bits'];shifted=cid>>sh['preshift_bits'];mini=shifted&((1<<bits)-1);sid=(shifted>>bits)&((1<<sh['shard_bits'])-1)
   name=f"{sid:0{(sh['shard_bits']+3)//4}x}.shard"
   if name not in self.sizes:return np.zeros(shape,dtype='<u2')
   trace['whole'].add(name);trace['ranges'].add((name,mini*16,16));idx=self.index.get((name,mini))
   if idx:trace['ranges'].add((name,*idx))
   if cid not in self.map:return np.zeros(shape,dtype='<u2')
   p,start,size,m=self.map[cid];req(p==name and m==mini)
   trace['ranges'].add((name,start,size))
   with (self.path/p).open('rb')as f:f.seek(start);raw=f.read(size);req(len(raw)==size)
   raw=decode(raw,sh['data_encoding'])
  req(len(raw)==math.prod(shape)*2,'raw clipped chunk size')
  return np.frombuffer(raw,dtype='<u2').reshape(shape,order='F')
 def query(self,lo,hi):
  trace={'whole':set(),'ranges':set()};out=np.zeros(tuple(hi[i]-lo[i]for i in range(3))+(self.shape[3],),dtype='<u2')
  cells=itertools.product(*(range(lo[i]//self.chunk[i],(hi[i]-1)//self.chunk[i]+1)for i in range(3)))
  for g in cells:
   b=self.read(g,trace);start=[g[i]*self.chunk[i]for i in range(3)];a=[max(lo[i],start[i])for i in range(3)];z=[min(hi[i],start[i]+b.shape[i])for i in range(3)]
   out[tuple(slice(a[i]-lo[i],z[i]-lo[i])for i in range(3))+(slice(None),)]=b[tuple(slice(a[i]-start[i],z[i]-start[i])for i in range(3))+(slice(None),)]
  return out,dict(whole=sum(self.sizes[p]for p in trace['whole']),selected=sum(n for _,_,n in trace['ranges']),range_count=len(trace['ranges']),files=len(trace['whole']))
def main():
 root=Path(sys.argv[1]);base=source();changed=base.copy();changed[6,7,1796,0]+=1;out=[]
 for label in ('plain','shard-raw','shard-gzip'):
  for phase,expected in [('base',base),('changed',changed)]:
   p=root/(label+'-'+phase);db=DB(p);t=ts.open({'driver':'neuroglancer_precomputed','kvstore':{'driver':'file','path':str(p)+'/'}}).result()
   trace={'whole':set(),'ranges':set()};assembled=np.zeros(db.shape,dtype='<u2');missing=0
   for g in db.coords:
    sl,shape,name=geo(g,db.shape,db.chunk,db.off);b=db.read(g,trace);req(np.array_equal(b,expected[sl]),('chunk',label,phase,g));assembled[sl]=b
    absent=(morton(g,db.grid)not in db.map)if db.sh else not(db.path/name).exists()
    if absent:missing+=1;req(not np.any(expected[sl]),'nonzero absent cell')
   req(np.array_equal(assembled,expected)and np.array_equal(t.read().result(),expected),'whole')
   rr=random.Random(5244);qs=[]
   for i in range(36):
    lo=[rr.randrange(db.shape[j])for j in range(3)];span=[(1,1,1),(2,3,8),(6,7,31)][i%3];hi=[min(db.shape[j],lo[j]+span[j])for j in range(3)];a,bytes_=db.query(lo,hi);sl=tuple(slice(lo[j],hi[j])for j in range(3))+(slice(None),)
    got=t[tuple(slice(lo[j]+db.off[j],hi[j]+db.off[j])for j in range(3))+(slice(None),)].read().result();req(np.array_equal(a,expected[sl])and np.array_equal(a,got),'query')
    qs.append(dict(lo=lo,hi=hi,sha256=sha(a.tobytes()),**bytes_))
   out.append(dict(label=label,phase=phase,grid=db.grid,chunks=len(db.coords),missing=missing,stored_chunks=len(db.map)if db.sh else len(db.coords)-missing,whole_sha=sha(assembled.tobytes()),queries=qs,exact=True))
 print(json.dumps(out,indent=2,sort_keys=True))
if __name__=='__main__':main()
