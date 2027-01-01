from pathlib import Path
import sys,json,struct,gzip,zlib,bz2,lzma,math,itertools,random
import numpy as np,zstandard as zstd,tensorstore as ts
from produce import source,sha
def req(x,msg='format'):
 if not x:raise ValueError(msg)
def decompress(raw,meta,expected):
 t=meta['type']
 if t=='raw':b=raw
 elif t=='gzip':b=zlib.decompress(raw)if meta.get('useZlib',False)else gzip.decompress(raw)
 elif t=='bzip2':b=bz2.decompress(raw)
 elif t=='xz':b=lzma.decompress(raw)
 elif t=='zstd':b=zstd.ZstdDecompressor().decompress(raw,max_output_size=expected)
 else:raise ValueError(t)
 req(len(b)==expected,'exact decoded chunk length');return b
class DB:
 def __init__(self,root):
  self.root=root;m=json.loads((root/'attributes.json').read_text());self.m=m;self.shape=tuple(m['dimensions']);self.block=tuple(m['blockSize']);self.rank=len(self.shape);self.grid=tuple(1+(x-1)//y for x,y in zip(self.shape,self.block));req(m['dataType']=='uint16'and self.rank==4 and len(self.block)==4)
  self.paths={}
  for p in root.rglob('*'):
   if not p.is_file() or p.name=='attributes.json'or p.name.endswith('.lock'):continue
   parts=p.relative_to(root).parts;req(len(parts)==self.rank and all(s.isdigit()for s in parts),'physical chunk path');g=tuple(map(int,parts));req(g not in self.paths,'duplicate chunk coordinate');self.paths[g]=p
 def read(self,g):
  start=tuple(g[i]*self.block[i]for i in range(self.rank));end=tuple(min(self.shape[i],start[i]+self.block[i])for i in range(self.rank));clipped=tuple(end[i]-start[i]for i in range(self.rank));p=self.paths.get(g)
  if p is None:return np.zeros(clipped,dtype='<u2'),None,0,0
  raw=p.read_bytes();req(len(raw)>=4,'header');mode,rank=struct.unpack_from('>HH',raw);req(mode==0 and rank==self.rank and len(raw)>=4+4*rank,'numeric mode0 header');dims=struct.unpack_from('>'+('I'*rank),raw,4)
  req(all(0<dims[i]<=self.block[i] and dims[i]>=clipped[i]for i in range(rank)),'physical block dimensions')
  b=decompress(raw[4+4*rank:],self.m['compression'],math.prod(dims)*2);a=np.frombuffer(b,dtype='>u2').reshape(dims,order='F').astype('<u2')
  visible=a[tuple(slice(0,c)for c in clipped)];hidden=np.ones(dims,dtype=bool);hidden[tuple(slice(0,c)for c in clipped)]=False
  return visible,dims,len(raw),int(np.count_nonzero(a[hidden]))
 def query(self,lo,hi):
  out=np.zeros(tuple(hi[i]-lo[i]for i in range(self.rank)),dtype='<u2');read=0;n=0
  for g in itertools.product(*(range(lo[i]//self.block[i],(hi[i]-1)//self.block[i]+1)for i in range(self.rank))):
   b,_,cost,_=self.read(g);read+=cost;n+=1
   start=tuple(g[i]*self.block[i]for i in range(self.rank));a=tuple(max(start[i],lo[i])for i in range(self.rank));z=tuple(min(start[i]+b.shape[i],hi[i])for i in range(self.rank));out[tuple(slice(a[i]-lo[i],z[i]-lo[i])for i in range(self.rank))]=b[tuple(slice(a[i]-start[i],z[i]-start[i])for i in range(self.rank))]
  return out,read,n
def main():
 root=Path(sys.argv[1]);prior=json.load(open('studies/5254/out/actual.json'));expected={}
 for x in prior:
  if x['phase']=='base':expected[x['label']]=x['source_sha']
  else:expected[x['label']]=x['grown_sha'];expected[x['label']+'-shrink']=x['shrink_source_sha']
 out=[]
 for p in sorted(root.iterdir()):
  if not p.is_dir():continue
  db=DB(p);t=ts.open({'driver':'n5','kvstore':{'driver':'file','path':str(p)+'/'}}).result();a=t.read().result();full=np.zeros(db.shape,dtype='<u2');missing=0;padded=0;clippedcount=0;hidden_nonzero=0;physical_outside=0
  for g in db.paths:
   if any(g[i]>=db.grid[i]for i in range(db.rank)):physical_outside+=1
  for g in itertools.product(*(range(n)for n in db.grid)):
   b,dims,_,hidden=db.read(g);st=tuple(g[i]*db.block[i]for i in range(db.rank));sl=tuple(slice(st[i],st[i]+b.shape[i])for i in range(db.rank));req(np.array_equal(b,a[sl]),('chunk',p.name,g))
   full[sl]=b;hidden_nonzero+=hidden
   if dims is None:missing+=1;req(not np.any(a[sl]),'virtual fill')
   elif dims!=b.shape:padded+=1
   elif dims!=db.block:clippedcount+=1
  req(np.array_equal(a,full)and sha(full.tobytes())==expected[p.name],('whole',p.name))
  rr=random.Random(5254);qs=[]
  for k in range(36):
   lo=[rr.randrange(db.shape[i])for i in range(db.rank)];span=(1,1,1,1)if k%2==0 else(4,3,41,2);hi=[min(db.shape[i],lo[i]+span[i])for i in range(db.rank)]
   b,bytes_,n=db.query(lo,hi);sl=tuple(slice(lo[i],hi[i])for i in range(db.rank));req(np.array_equal(b,a[sl])and np.array_equal(b,t[sl].read().result()),'selected')
   qs.append(dict(lo=lo,hi=hi,sha256=sha(b.tobytes()),logical_chunk_bytes=bytes_,chunks=n))
  out.append(dict(label=p.name,shape=db.shape,grid=db.grid,missing=missing,padded=padded,clipped_physical=clippedcount,hidden_nonzero=hidden_nonzero,outside_grid_files=physical_outside,physical_chunks=len(db.paths),whole_sha=sha(full.tobytes()),queries=qs,exact=True))
 print(json.dumps(out,indent=2,sort_keys=True))
if __name__=='__main__':main()
