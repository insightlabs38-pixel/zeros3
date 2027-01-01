from pathlib import Path
import sys,json,hashlib,gzip,io,itertools,struct,random,math
import numpy as np
import tensorstore as ts
from produce import source,sha
import mmh3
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
def route(cid,sh):
 shifted=cid>>sh['preshift_bits']
 if sh['hash']=='identity':return shifted
 req(sh['hash']=='murmurhash3_x86_128');return mmh3.hash128(shifted.to_bytes(8,'little'),seed=0,x64arch=False,signed=False)&((1<<64)-1)
def seg_header(raw,shape,block,coord):
 req(len(raw)>=4 and int.from_bytes(raw[:4],'little')==1,'single channel offset')
 body=raw[4:];grid=tuple((shape[i]+block[i]-1)//block[i]for i in range(3));headers=8*math.prod(grid);req(len(body)>=headers)
 x,y,z=coord;h=8*(x+grid[0]*(y+grid[1]*z));a,b=struct.unpack_from('<II',body,h);lut=4*(a&0xffffff);bits=a>>24;values=4*b
 req(bits in (0,1,2,4,8,16,32) and headers<=lut<len(body),'block header or LUT')
 if bits: req(headers<=values and values+4*((bits*math.prod(block)+31)//32)<=len(body),'block indices bounds')
 return body,h,lut,bits,values
def segmentation(raw,shape,block,dtype,stats):
 out=np.zeros(shape,dtype=dtype);grid=tuple((shape[i]+block[i]-1)//block[i]for i in range(3));tables=set();count=0
 for g in itertools.product(*(range(n)for n in grid)):
  b,h,lut,bits,val=seg_header(raw,shape,block,g);tables.add(lut);stats.append(bits);count+=1
  start=[g[i]*block[i]for i in range(3)];clipped=[min(block[i],shape[i]-start[i])for i in range(3)]
  for pos in itertools.product(*(range(n)for n in clipped)):
   bit=bits*(pos[0]+block[0]*(pos[1]+block[1]*pos[2]));code=0 if bits==0 else (struct.unpack_from('<I',b,val+4*(bit//32))[0]>>(bit%32))&((1<<bits)-1)
   off=lut+dtype.itemsize*code;req(off+dtype.itemsize<=len(b),'lookup bounds')
   out[start[0]+pos[0],start[1]+pos[1],start[2]+pos[2],0]=int.from_bytes(b[off:off+dtype.itemsize],'little')
 return out
def point(raw,shape,block,dtype,pos):
 coord=tuple(pos[i]//block[i]for i in range(3));local=tuple(pos[i]%block[i]for i in range(3));b,h,lut,bits,val=seg_header(raw,shape,block,coord)
 bit=bits*(local[0]+block[0]*(local[1]+block[1]*local[2]));offset=val+4*(bit//32);code=0 if bits==0 else (struct.unpack_from('<I',b,offset)[0]>>(bit%32))&((1<<bits)-1);off=lut+dtype.itemsize*code;req(off+dtype.itemsize<=len(b),'point lookup bounds')
 # Exact logical subchunk read ranges after raw shard/minishard locator, channel+block+word+label.
 return int.from_bytes(b[off:off+dtype.itemsize],'little'),4+8+(4 if bits else 0)+dtype.itemsize
class DB:
 def __init__(self,path):
  self.root=path;self.info=json.loads((path/'info').read_text());s=self.info['scales'][0]
  req(self.info['data_type'] in ('uint32','uint64') and self.info['num_channels']==1 and s['encoding']=='compressed_segmentation' and len(s['chunk_sizes'])==1);self.dtype=np.dtype('<u4' if self.info['data_type']=='uint32' else '<u8');self.block=tuple(s['compressed_segmentation_block_size']);self.blockstats=[]
  self.shape=tuple(s['size'])+(1,);self.chunk=tuple(s['chunk_sizes'][0]);self.off=s['voxel_offset'];self.path=path/s['key'];self.sh=s.get('sharding');self.grid=tuple((self.shape[i]+self.chunk[i]-1)//self.chunk[i]for i in range(3));self.coords=list(itertools.product(*(range(n)for n in self.grid)));self.ids={morton(g,self.grid):g for g in self.coords}
  req(len(self.ids)==len(self.coords),'compressed Morton uniqueness');self.map={};self.index={};self.sizes={}
  if self.sh is None:return
  sh=self.sh;req(sh['hash'] in ('identity','murmurhash3_x86_128') and sh['@type']=='neuroglancer_uint64_sharded_v1');bits=sh['minishard_bits'];n=1<<bits;header=n*16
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
     shifted=route(cid,sh);req((shifted&(n-1))==mini and ((shifted>>bits)&((1<<sh['shard_bits'])-1))==sid,'route')
     self.map[cid]=(p.name,start,size,mini);lastID=cid;spans.append((start,end))
    self.index[(p.name,mini)]=(header+a,z-a)
   for (_,z),(a,_)in zip(sorted(spans),sorted(spans)[1:]):req(z<=a,'overlapping metadata/data')
 def read(self,g,trace):
  sl,shape,name=geo(g,self.shape,self.chunk,self.off);cid=morton(g,self.grid)
  if self.sh is None:
   p=self.path/name
   if not p.exists():return np.zeros(shape,dtype=self.dtype)
   raw=p.read_bytes();trace['whole'].add(name);trace['ranges'].add((name,0,len(raw)));self.sizes[name]=len(raw)
  else:
   sh=self.sh;bits=sh['minishard_bits'];shifted=route(cid,sh);mini=shifted&((1<<bits)-1);sid=(shifted>>bits)&((1<<sh['shard_bits'])-1)
   name=f"{sid:0{(sh['shard_bits']+3)//4}x}.shard"
   if name not in self.sizes:return np.zeros(shape,dtype=self.dtype)
   trace['whole'].add(name);trace['ranges'].add((name,mini*16,16));idx=self.index.get((name,mini))
   if idx:trace['ranges'].add((name,*idx))
   if cid not in self.map:return np.zeros(shape,dtype=self.dtype)
   p,start,size,m=self.map[cid];req(p==name and m==mini)
   trace['ranges'].add((name,start,size))
   with (self.path/p).open('rb')as f:f.seek(start);raw=f.read(size);req(len(raw)==size)
   raw=decode(raw,sh['data_encoding'])
  return segmentation(raw,shape,self.block,self.dtype,self.blockstats)
 def query(self,lo,hi):
  trace={'whole':set(),'ranges':set()};out=np.zeros(tuple(hi[i]-lo[i]for i in range(3))+(self.shape[3],),dtype=self.dtype)
  cells=itertools.product(*(range(lo[i]//self.chunk[i],(hi[i]-1)//self.chunk[i]+1)for i in range(3)))
  for g in cells:
   b=self.read(g,trace);start=[g[i]*self.chunk[i]for i in range(3)];a=[max(lo[i],start[i])for i in range(3)];z=[min(hi[i],start[i]+b.shape[i])for i in range(3)]
   out[tuple(slice(a[i]-lo[i],z[i]-lo[i])for i in range(3))+(slice(None),)]=b[tuple(slice(a[i]-start[i],z[i]-start[i])for i in range(3))+(slice(None),)]
  return out,dict(whole=sum(self.sizes[p]for p in trace['whole']),selected=sum(n for _,_,n in trace['ranges']),range_count=len(trace['ranges']),files=len(trace['whole']))
def main():
 root=Path(sys.argv[1]);results=[]
 for label in ('u32-raw','u32-gzip','u64-raw','u64-gzip'):
  p=root/label;db=DB(p);source_data=source(db.dtype.str);t=ts.open({'driver':'neuroglancer_precomputed','kvstore':{'driver':'file','path':str(p)+'/'}}).result()
  trace={'whole':set(),'ranges':set()};assembled=np.zeros(db.shape,dtype=db.dtype);missing=0
  for g in db.coords:
   sl,shape,name=geo(g,db.shape,db.chunk,db.off);b=db.read(g,trace);req(np.array_equal(b,source_data[sl]),('chunk',label,g));assembled[sl]=b
   if morton(g,db.grid)not in db.map:missing+=1;req(not np.any(source_data[sl]),'fill')
  req(np.array_equal(assembled,source_data)and np.array_equal(t.read().result(),source_data),'whole')
  counts={str(k):db.blockstats.count(k)for k in sorted(set(db.blockstats))}
  rr=random.Random(5245);qs=[];selected_block=[]
  for i in range(64):
   pos=tuple(rr.randrange(db.shape[j])for j in range(3));hi=tuple(x+1 for x in pos);a,read=db.query(pos,hi);expected=int(source_data[pos+(0,)]);req(int(a.item())==expected and int(t[tuple(pos[j]+db.off[j]for j in range(3))+(0,)].read().result())==expected,'point')
   g=tuple(pos[i]//db.chunk[i]for i in range(3));cid=morton(g,db.grid)
   if cid in db.map:
    name,start,size,mini=db.map[cid]
    with (db.path/name).open('rb')as f:f.seek(start);raw=f.read(size)
    data=decode(raw,db.sh['data_encoding']);sl,shape,_=geo(g,db.shape,db.chunk,db.off);local=tuple(pos[j]-g[j]*db.chunk[j]for j in range(3));value,n=point(data,shape,db.block,db.dtype,local);req(value==expected,'independent direct block point')
    if db.sh['data_encoding']=='raw':selected_block.append(dict(chunk_bytes=size,block_point_bytes=n,index_bytes=16+db.index[(name,mini)][1]))
   qs.append(dict(pos=pos,value=expected,**read))
  results.append(dict(label=label,shape=db.shape,grid=db.grid,missing=missing,actual_chunks=len(db.map),raw_sha=sha(assembled.tobytes()),block_bits=counts,selected_block=selected_block,queries=qs,exact=True))
 print(json.dumps(results,indent=2,sort_keys=True))
if __name__=='__main__':main()
