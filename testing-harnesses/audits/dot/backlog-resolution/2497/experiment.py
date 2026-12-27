import hashlib,json,pathlib,struct,math,itertools,random,time
import blosc2,msgpack,numpy as np
p=pathlib.Path(__file__).parent;old=json.loads((p.parent/'2495/fixtures.json').read_text());extra=json.loads((p.parent/'2496/data/manifest.json').read_text()); rows=[r for r in old if r['name'] in ('map-old','map-new','point-old','point-new','asarray-zeros','full-zeros')]+[dict(path=str(p.parent/'2496/data'/r['file']),sha=r['sha'],name=r['file'].removesuffix('.b2nd')) for r in extra]
def sha(x):return hashlib.sha256(x).hexdigest()
class View:
 def __init__(self,path):
  self.file=path.open('rb');self.length=path.stat().st_size;self.nread=0;self.calls=0
  a=self.read(0,47);assert a[2:10]==b'b2frame\0';h=struct.unpack_from('>I',a,11)[0]; data=struct.unpack_from('>Q',a,39)[0]; self.h=h;self.end=h+data
  self.header=a+self.read(47,h-47); hdr=msgpack.unpackb(self.header,raw=False,strict_map_key=False);off=hdr[-1][1]['b2nd'];assert self.header[off]==0xc6; n=struct.unpack_from('>I',self.header,off+1)[0]; version,dims,shape,chunks,blocks,dtypefmt,dtype=msgpack.unpackb(self.header[off+5:off+5+n],raw=False);assert version==0 and dims==len(shape)==len(chunks)==len(blocks)==3 and dtypefmt==0
  self.shape=tuple(shape);self.chunks=tuple(chunks);self.blocks=tuple(blocks);self.dtype=np.dtype(dtype);self.grid=tuple(math.ceil(s/c) for s,c in zip(shape,chunks));self.bg=tuple(math.ceil(c/b) for c,b in zip(chunks,blocks));self.ext=tuple(g*b for g,b in zip(self.bg,blocks));self.bd=math.prod(self.ext)*self.dtype.itemsize
  tr=self.read(self.length-23,23);assert tr[0]==0xce and tr[5]==0xd8; nt=struct.unpack_from('>I',tr,1)[0]; ni=self.length-self.end-nt;idx=self.read(self.end,ni); raw=blosc2.decompress2(idx); assert len(raw)==8*math.prod(self.grid);self.offsets=struct.unpack('<'+'Q'*(len(raw)//8),raw);self.meta_bytes,self.meta_calls=self.nread,self.calls
 def read(self,o,n):
  assert 0<=o<=self.length and 0<=n<=self.length-o;self.file.seek(o);b=self.file.read(n);assert len(b)==n;self.nread+=n;self.calls+=1;return b
 def query(self,q):
  n0,c0=self.nread,self.calls;out=np.empty(tuple(hi-lo for lo,hi in q),dtype=self.dtype);seen={}; logical=0;special=0; touched=0;written=0
  for idx in itertools.product(*(range(lo//c,(hi-1)//c+1) for (lo,hi),c in zip(q,self.chunks))):
   k=np.ravel_multi_index(idx,self.grid);off=self.offsets[k];touched+=1
   if off>>63:
    assert off==0x8100000000000000;arr=np.zeros(self.ext,dtype=self.dtype);special+=1
   else:
    if off not in seen:
     assert off<self.end-self.h;head=self.read(self.h+off,16);n=struct.unpack_from('<I',head,12)[0]; assert n>=16 and off+n<=self.end-self.h;raw=blosc2.decompress2(head+self.read(self.h+off+16,n-16));assert len(raw)==self.bd;logical+=len(raw)
     # Producer block-major layout: all blocks in row-major order, each block in row-major element order.
     seen[off]=np.frombuffer(raw,dtype=self.dtype).reshape(self.bg+self.blocks).transpose(0,3,1,4,2,5).reshape(self.ext)
    arr=seen[off]
   lo=tuple(max(a,i*c) for (a,_),i,c in zip(q,idx,self.chunks));hi=tuple(min(b,(i+1)*c,s) for (_,b),i,c,s in zip(q,idx,self.chunks,self.shape)); assert all(a<b for a,b in zip(lo,hi)); dst=tuple(slice(a-qa,b-qa) for a,b,(qa,_) in zip(lo,hi,q));src=tuple(slice(a-i*c,b-i*c) for a,b,i,c in zip(lo,hi,idx,self.chunks));out[dst]=arr[src];written+=math.prod(b-a for a,b in zip(lo,hi))
  assert written==out.size
  return out,dict(data_read=self.nread-n0,data_calls=self.calls-c0,decoded=logical,physical=len(seen),special=special,touched=touched,output=out.nbytes)
results=[]
for r in rows:
 path=pathlib.Path(r['path']); assert sha(path.read_bytes())==r['sha'];v=View(path);x=blosc2.open(str(path),mode='r');assert tuple(x.shape)==v.shape and tuple(x.chunks)==v.chunks and tuple(x.blocks)==v.blocks and x.dtype==v.dtype
 s=v.shape;qs=[('full',tuple((0,n) for n in s)),('point',tuple((n//2,n//2+1) for n in s)),('series',((0,s[0]),(s[1]//2,s[1]//2+1),(s[2]//2,s[2]//2+1))),('map',((s[0]//2,s[0]//2+1),(0,s[1]),(0,s[2]))),('region',tuple((n//3,min(n,n//3+max(1,n//10))) for n in s))]
 rng=random.Random(2497)
 for i in range(16):
  starts=[rng.randrange(n) for n in s]; widths=[max(1,s[0]//128),max(1,s[1]//6),max(1,s[2]//7)];qs.append(('random-window',tuple((a,min(n,a+w)) for a,n,w in zip(starts,s,widths))))
 rr=[]
 for kind,q in qs:
  start=time.perf_counter();out,m=v.query(q);wall=time.perf_counter()-start;ref=x[tuple(slice(a,b) for a,b in q)];assert np.array_equal(out,ref),(r['name'],kind,q);rr.append(dict(kind=kind,slices=q,wall_ms=wall*1000,sha=sha(out.tobytes()),**m))
 results.append(dict(name=r['name'],frame=v.length,meta=v.meta_bytes,meta_calls=v.meta_calls,queries=rr));print(r['name'],'frame',v.length,'metadata',v.meta_bytes,'point/series/map/region bytes',*[q['data_read'] for q in rr[1:5]],'full verified',rr[0]['data_read'],'random median',int(np.median([q['data_read'] for q in rr[5:]])))
 v.file.close()
(p/'results.json').write_text(json.dumps(dict(blosc2=blosc2.__version__,numpy=np.__version__,results=results),indent=2)+'\n')
