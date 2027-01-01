from pathlib import Path
import struct,bisect,gzip,hashlib,json,itertools,math
from collections import OrderedDict
import numpy as np,pysam
def req(x,msg):
 if not x:raise ValueError(msg)
def sha(b):return hashlib.sha256(b).hexdigest()
def canon(a):
 a=np.ascontiguousarray(a);return a.astype(a.dtype.newbyteorder('<'),copy=False).tobytes()
class Index:
 def __init__(self,p):
  self.p=p;self.rows=[];self.total=0;self.wire_size=p.stat().st_size;at=0;rawhash=hashlib.sha256();wirehash=hashlib.sha256()
  with p.open('rb')as f:
   while at<self.wire_size:
    f.seek(at);h=f.read(12);req(len(h)==12 and h[:3]==b'\x1f\x8b\x08' and h[3]&4,'BGZF header');xlen=struct.unpack_from('<H',h,10)[0];extra=f.read(xlen);j=0;size=None
    while j<len(extra):
     req(j+4<=len(extra),'subfield');tag=extra[j:j+2];n=struct.unpack_from('<H',extra,j+2)[0];req(j+4+n<=len(extra),'subfield length')
     if tag==b'BC':req(size is None and n==2,'BC length');size=struct.unpack_from('<H',extra,j+4)[0]+1
     j+=4+n
    req(size is not None and 18<=size<=65536 and at+size<=self.wire_size,'BGZF extent');f.seek(at);b=f.read(size);a=gzip.decompress(b);req(len(a)<=65536 and struct.unpack_from('<I',b,len(b)-4)[0]==len(a),'BGZF decoded extent');self.rows.append(dict(coff=at,csize=size,uoff=self.total,usize=len(a),sha256=sha(b)));wirehash.update(b);rawhash.update(a);self.total+=len(a);at+=size
  req(at==self.wire_size and self.rows[-1]['usize']==0,'complete BGZF source');self.wire_sha=wirehash.hexdigest();self.raw_sha=rawhash.hexdigest();self.starts=[r['uoff']for r in self.rows]
 def read(self,o,n,cache,cap,stats,verify=None):
  req(0<=o<=self.total and 0<=n<=self.total-o,'range');out=bytearray()
  if verify and n:
   k=bisect.bisect_right(self.starts,o)-1;r=self.rows[k];verify.seek((r['coff']<<16)|(o-r['uoff']));expected=verify.read(n)
  end=o+n
  while o<end:
   k=bisect.bisect_right(self.starts,o)-1;r=self.rows[k];a=cache.get(k)
   if a is None:
    with self.p.open('rb',buffering=0)as f:f.seek(r['coff']);b=f.read(r['csize'])
    req(sha(b)==r['sha256'],'source-bound member identity');a=gzip.decompress(b);req(len(a)==r['usize'],'decoded member length');stats[0]+=len(b);stats[1]+=len(a);stats[2]+=1
    if len(a)<=cap:
     while sum(map(len,cache.values()))+len(a)>cap and cache:cache.popitem(last=False)
     cache[k]=a
   else:cache.move_to_end(k)
   q=min(end,r['uoff']+r['usize']);req(q>o,'progress');out.extend(a[o-r['uoff']:q-r['uoff']]);o=q
  if verify and n:req(out==expected,'independent htslib seek')
  return bytes(out)
def select(idx,x,q,cache,cap,verify=None):
 dtype=np.dtype(x['dtype']);shape=x['shape'];lo,hi=q['lo'],q['hi'];out=np.zeros(tuple(h-l for l,h in zip(lo,hi)),dtype=dtype);strides=[math.prod(shape[:i])for i in range(len(shape))];w=dtype.itemsize;stats=[0,0,0]
 for tail in itertools.product(*(range(lo[i],hi[i])for i in range(1,len(shape)))):
  o=x['offset']+w*(lo[0]+sum(tail[i-1]*strides[i]for i in range(1,len(shape))));n=w*(hi[0]-lo[0]);b=idx.read(o,n,cache,cap,stats,verify);out[(slice(None),)+tuple(tail[i-1]-lo[i]for i in range(1,len(shape)))]=np.frombuffer(b,dtype=dtype)
 req(sha(canon(out))==q['raw_sha'],'actual raw voxel digest');scaled=out if x['slope']==1 and x['inter']==0 else out.astype('f8')*x['slope']+x['inter'];req(sha(canon(scaled))==q['scaled_value_sha'],'actual scaled voxel digest');return dict(encoded=stats[0],decoded=stats[1],reads=stats[2])
def main():
 root=Path('/tmp/zs-bgzf-nifti5272-restored');rows=json.load(open('studies/5272/out/producer.json'));res=[]
 for x in rows:
  p=root/x['label'];idx=Index(p);req(idx.total==x['plain_bytes']and idx.raw_sha==x['plain_sha']and idx.wire_sha==x['bgzf_sha'],'whole producer identity');global_cache=OrderedDict();queries=[]
  with pysam.BGZFile(str(p),'rb')as ext:
   for q in x['queries']:
    cold=select(idx,x,q,OrderedDict(),1<<20,ext);warm=select(idx,x,q,global_cache,256<<10);queries.append(dict(lo=q['lo'],hi=q['hi'],cold=cold,bounded_warm=warm))
  res.append(dict(label=x['label'],plain_bytes=idx.total,bgzf_bytes=idx.wire_size,ordinary_gzip_bytes=x['ordinary_gzip_bytes'],initial_verified_scan_bytes=idx.wire_size,index_rows=idx.rows,gzi_bytes=8+16*(len(idx.rows)-1),bound_index_bytes=64+64*len(idx.rows),queries=queries,exact=True))
 print(json.dumps(res,indent=2,sort_keys=True))
if __name__=='__main__':main()
