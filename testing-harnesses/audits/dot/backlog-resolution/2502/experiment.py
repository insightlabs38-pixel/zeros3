import hashlib,json,pathlib,struct,math,itertools,time
import blosc2,msgpack,numpy as np
p=pathlib.Path(__file__).parent;fixtures={x['name']:x for x in json.loads((p.parent/'2495/fixtures.json').read_text())};extra=json.loads((p.parent/'2496/data/manifest.json').read_text());fixtures.update({x['file'].removesuffix('.b2nd'):dict(path=str(p.parent/'2496/data'/x['file']),sha=x['sha']) for x in extra});prior=json.loads((p.parent/'2497/results.json').read_text())['results']
def sha(x):return hashlib.sha256(x).hexdigest()
class Reader:
 def __init__(self,path):
  self.f=path.open('rb');self.size=path.stat().st_size;self.count=0;self.calls=0;h=self.read(0,47);assert h[2:10]==b'b2frame\0';self.h=struct.unpack_from('>I',h,11)[0];self.end=self.h+struct.unpack_from('>Q',h,39)[0];hd=msgpack.unpackb(h+self.read(47,self.h-47),raw=False,strict_map_key=False);_,dims,self.shape,self.ch,self.bl,fmt,dt=msgpack.unpackb(hd[-1][2][0],raw=False);assert dims==3 and fmt==0;self.dt=np.dtype(dt);self.grid=tuple(math.ceil(a/b) for a,b in zip(self.shape,self.ch));self.bg=tuple(math.ceil(a/b) for a,b in zip(self.ch,self.bl));self.bs=math.prod(self.bl)*self.dt.itemsize
  tr=self.read(self.size-23,23);assert tr[0]==0xce and tr[5]==0xd8;tn=struct.unpack_from('>I',tr,1)[0];idx=blosc2.decompress2(self.read(self.end,self.size-self.end-tn));assert len(idx)==8*math.prod(self.grid);self.off=struct.unpack('<'+'Q'*(len(idx)//8),idx);self.meta=self.count
 def read(self,o,n):assert 0<=o and 0<=n and o+n<=self.size;self.f.seek(o);v=self.f.read(n);assert len(v)==n;self.count+=n;self.calls+=1;return v
 def query(self,q):
  at,cc=self.count,self.calls;out=np.empty(tuple(b-a for a,b in q),dtype=self.dt);heads={};blocks={};decoded=0;virtual=0;written=0
  for ci in itertools.product(*(range(a//c,(b-1)//c+1) for (a,b),c in zip(q,self.ch))):
   k=np.ravel_multi_index(ci,self.grid);off=self.off[k];origin=tuple(i*c for i,c in zip(ci,self.ch));low=tuple(max(a,o) for (a,_),o in zip(q,origin));high=tuple(min(b,o+c,n) for (_,b),o,c,n in zip(q,origin,self.ch,self.shape));assert all(a<b for a,b in zip(low,high));virt=bool(off>>63)
   if virt:assert off==0x8100000000000000
   elif off not in heads:
    base=self.h+off;h=self.read(base,32);n,bs,cb=struct.unpack_from('<III',h,4);assert h[0]==5 and h[2]&5==5 and not h[2]&8 and not h[31]&0x8f and not h[30]&1 and bs==self.bs and n==bs*math.prod(self.bg) and base+cb<=self.end;sp=(h[31]>>4)&7
    if sp:
     if sp==1:assert cb==32;value=0
     elif sp==3:assert cb==32+self.dt.itemsize;value=np.frombuffer(self.read(base+32,self.dt.itemsize),dtype=self.dt)[0]
     else:raise AssertionError("unqualified physical special value")
     heads[off]=(h,sp,value,None)
    elif h[2]&2:assert cb==32+n;heads[off]=(h,0,None,None)
    else:
     nb=n//bs;tbl=self.read(base+32,nb*4);offs=struct.unpack('<'+'I'*nb,tbl);sort=sorted(offs);assert len(set(sort))==nb and sort[0]==32+nb*4 and sort[-1]<cb;ends={a:b for a,b in zip(sort,sort[1:]+[cb])};heads[off]=(h,0,offs,ends)
   for bi in itertools.product(*(range((a-o)//b,(z-1-o)//b+1) for a,z,o,b in zip(low,high,origin,self.bl))):
    n=int(np.ravel_multi_index(bi,self.bg));bo=tuple(o+i*b for o,i,b in zip(origin,bi,self.bl));lo=tuple(max(a,o) for a,o in zip(low,bo));hi=tuple(min(a,o+b) for a,o,b in zip(high,bo,self.bl));assert all(a<b for a,b in zip(lo,hi))
    if virt:arr=np.zeros(self.bl,dtype=self.dt);virtual+=1
    elif (off,n) in blocks:arr=blocks[off,n]
    else:
     h,sp,offs,ends=heads[off];base=self.h+off
     if sp:arr=np.full(self.bl,offs,dtype=self.dt)
     elif offs is None:
      raw=self.read(base+32+n*self.bs,self.bs);decoded+=len(raw);arr=np.frombuffer(raw,dtype=self.dt).reshape(self.bl)
     else:
      start=offs[n];part=self.read(base+start,ends[start]-start);one=bytearray(h);struct.pack_into('<III',one,4,self.bs,self.bs,36+len(part));raw=blosc2.decompress2(bytes(one)+struct.pack('<I',36)+part);assert len(raw)==self.bs;decoded+=len(raw);arr=np.frombuffer(raw,dtype=self.dt).reshape(self.bl)
     blocks[off,n]=arr
    dst=tuple(slice(a-qa,b-qa) for a,b,(qa,_) in zip(lo,hi,q));src=tuple(slice(a-o,b-o) for a,b,o in zip(lo,hi,bo));out[dst]=arr[src];written+=math.prod(b-a for a,b in zip(lo,hi))
  assert written==out.size
  return out,dict(physical_bytes=self.count-at,calls=self.calls-cc,decoded=decoded,physical_chunks=len(heads),blocks=len(blocks),virtual_blocks=virtual,output_bytes=out.nbytes)
results=[]
for a in prior:
 f=fixtures[a['name']];path=pathlib.Path(f['path']);assert sha(path.read_bytes())==f['sha'];r=Reader(path);x=blosc2.open(str(path),mode='r');qout=[]
 for q in a['queries']:
  st=time.perf_counter();arr,m=r.query(q['slices']);wall=time.perf_counter()-st;ref=x[tuple(slice(a,b) for a,b in q['slices'])];assert np.array_equal(arr,ref) and sha(arr.tobytes())==q['sha'],(a['name'],q['kind']);qout.append(dict(kind=q['kind'],slices=q['slices'],whole_chunk_bytes=q['data_read'],whole_chunk_decoded=q['decoded'],sha=q['sha'],wall_ms=wall*1000,**m))
 print(a['name'],'metadata',r.meta,'point/series/map/region block/whole',*[f"{q['physical_bytes']}/{q['whole_chunk_bytes']}" for q in qout[1:5]],'random median',int(np.median([q['physical_bytes'] for q in qout[5:]])),int(np.median([q['whole_chunk_bytes'] for q in qout[5:]])));results.append(dict(name=a['name'],meta=r.meta,queries=qout));r.f.close()
(p/'results.json').write_text(json.dumps(dict(blosc2=blosc2.__version__,numpy=np.__version__,results=results),indent=2)+'\n')
