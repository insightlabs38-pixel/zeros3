from pathlib import Path
import struct,hashlib,sys,json,zstandard as zstd
from dataclasses import dataclass
MAX=64<<20;CAP=1<<20
def req(x,msg='format'):
 if not x:raise ValueError(msg)
def sha(b):return hashlib.sha256(b).hexdigest()
def crc32c(b):
 c=0xffffffff
 for x in b:
  c^=x
  for _ in range(8):c=(c>>1)^(0x82f63b78 if c&1 else 0)
 return c^0xffffffff
class Cur:
 def __init__(self,b):self.b=b;self.i=0
 def take(self,n):
  req(0<=n<=len(self.b)-self.i,'truncated');v=self.b[self.i:self.i+n];self.i+=n;return v
 def byte(self):return self.take(1)[0]
 def u(self):
  v=0
  for i in range(10):
   x=self.byte();req(i<9 or x<=1,'integer overflow');v|=(x&127)<<(7*i)
   if x<128:req(i==0 or x!=0,'noncanonical integer');return v
  raise ValueError('integer')
 def many(self,n,fn=None):req(0<=n<=CAP,'entry cap');return [(fn or self.u)() for _ in range(n)]
 def count(self):n=self.u();req(n<=CAP,'entry cap');return n
 def done(self):req(self.i==len(self.b),'trailing metadata')
def frame(b,magic):
 req(18<=len(b)<=MAX and int.from_bytes(b[:4],'big')==magic and int.from_bytes(b[4:12],'little')==len(b),'frame identity')
 req(crc32c(b[:-4])==int.from_bytes(b[-4:],'little'),'CRC32C');c=Cur(b[12:-4]);req(c.u()==0,'version');codec=c.u();payload=b[12+c.i:-4]
 if codec==1:
  # One complete standard Zstd frame, bounded decoded size.
  with zstd.ZstdDecompressor().stream_reader(payload,read_across_frames=False) as r:decoded=r.read(MAX+1);req(len(decoded)<=MAX,'decoded cap')
  verify=zstd.ZstdDecompressor().decompressobj();again=verify.decompress(payload);req(verify.eof and not verify.unused_data and again==decoded,'exact zstd frame');payload=decoded
 else:req(codec==0,'codec')
 return Cur(payload),codec
@dataclass(frozen=True)
class Ref:
 path:bytes;offset:int;length:int;base:bytes
class DB:
 def __init__(self,path):self.root=Path(path);self.frames={};self.version={};self.values={};self.visits=0
 def path(self,p):
  req(p and b'\\' not in p and b'\0' not in p,'local path')
  parts=p.split(b'/');req(all(x not in (b'',b'.',b'..') for x in parts),'local relative path')
  q=self.root.joinpath(*[x.decode('utf-8') for x in parts]);req(q.is_file() and not q.is_symlink(),'local regular file');return q
 def get(self,r):
  q=self.path(r.path);req(0<=r.offset<=r.offset+r.length<=q.stat().st_size and r.length<=MAX,'physical extent')
  with q.open('rb') as f:f.seek(r.offset);b=f.read(r.length)
  req(len(b)==r.length,'short extent');return b
 def table(self,c,base):
  n=c.count();prefix=[0]+c.many(max(0,n-1));suffix=c.many(n);bases=c.many(n);out=[];prev=b'';prevbase=0
  for i in range(n):
   a=prefix[i];req(a<=len(prev),'file path prefix');p=prev[:a]+c.take(suffix[i]);k=bases[i];req(k<=len(p) and len(base+p)<=65535,'file path length')
   if i and a>min(k,prevbase):req(p[:k]==prev[:prevbase],'transitive base prefix')
   out.append((base+p,base+p[:k]));prev,prevbase=p,k
  return out
 def refs(self,c,n,files,allow_empty=False,lengths=None):
  ids=c.many(n);off=c.many(n);ln=c.many(n) if lengths is None else lengths;out=[]
  for i,o,l in zip(ids,off,ln):
   req(i<len(files),'file table index');p,t=files[i]
   if allow_empty and p==b'' and o==l==(1<<64)-1:out.append(None);continue
   req(p and l>0,'nonempty reference');out.append(Ref(p,o,l,t))
  return out
 def keys(self,c,n,interior=False):
  pref=[0]+c.many(max(0,n-1));suff=c.many(n);common=c.many(n) if interior else None;out=[];prev=b''
  for i in range(n):
   req(pref[i]<=len(prev),'key prefix');k=prev[:pref[i]]+c.take(suff[i]);req(not out or prev<k,'key order');out.append(k);prev=k
  return out,common
 def meta(self,r,magic):
  self.visits+=1;req(self.visits<=CAP,'node visits')
  b=self.get(r);self.frames[(r.path,r.offset,r.length)]=(magic,sha(b))
  return frame(b,magic)[0]
 def leaves(self,c,files):
  n=c.count();gens=c.many(n);height=c.many(n,c.byte);refs=self.refs(c,n,files,True);keys=c.many(n);tree=c.many(n);indirect=c.many(n);times=c.many(n,lambda:int.from_bytes(c.take(8),'little'))
  req(all(g>0 for g in gens) and all(a<b for a,b in zip(gens,gens[1:])),'generation order')
  for i,g in enumerate(gens):
   req(g not in self.version,'duplicate version');self.version[g]=(height[i],refs[i],keys[i],tree[i],indirect[i],times[i])
 def interiors(self,c,files,height=None):
  n=c.count();gens=c.many(n);refs=self.refs(c,n,files);counts=c.many(n);times=c.many(n,lambda:int.from_bytes(c.take(8),'little'));heights=c.many(n,c.byte) if height is None else [height-1]*n
  req(all(g>0 for g in gens) and all(a<b for a,b in zip(gens,gens[1:])),'version child order')
  return list(zip(gens,refs,counts,times,heights))
 def manifest(self,p):
  b=p.read_bytes();c,codec=frame(b,0x0cdb3a2a);uuid=c.take(16);kind=c.u();inline=c.u();node=c.u();arity=c.byte();comp=c.u()
  req(kind in (0,1) and 1<=arity<=16 and comp in (0,1),'manifest config')
  level=int.from_bytes(c.take(4),'little',signed=True) if comp else None
  if kind==0:
   files=self.table(c,b'');self.leaves(c,files);children=self.interiors(c,files)
   for g,r,n,t,h in children:self.versionnode(r,h,arity)
  c.done();return dict(uuid=uuid.hex(),kind=kind,inline=inline,node=node,arity=arity,compression=comp,level=level,frame_codec=codec)
 def versionnode(self,r,height,arity):
  c=self.meta(r,0x0cdb1234);a,h=c.byte(),c.byte();req(a==arity and h==height and (h+1)*a<64,'version height');files=self.table(c,r.base)
  if h==0:self.leaves(c,files)
  else:
   children=self.interiors(c,files,h)
   for g,ref,n,t,ch in children:self.versionnode(ref,ch,arity)
  c.done()
 def open(self):
  m=self.manifest(self.root/'manifest.ocdbt')
  if m['kind']==1:
   names=sorted(p for p in self.root.glob('manifest.*') if p.name!='manifest.ocdbt' and len(p.name)==25);req(names,'numbered manifest')
   newest=self.manifest(names[-1]);req(newest['kind']==0 and all(m[k]==newest[k] for k in ('uuid','inline','node','arity','compression','level')),'config mismatch')
   req(max(self.version)==int(names[-1].name.split('.')[1],16),'numbered manifest generation')
  return m
 def btree(self,r,h,prefix=b''):
  c=self.meta(r,0x0cdb20de);height=c.byte();req(height==h,'B+tree height');files=self.table(c,r.base);n=c.count();keys,common=self.keys(c,n,h>0)
  out=[]
  if h:
   refs=self.refs(c,n,files);counts=c.many(n);tree=c.many(n);ind=c.many(n)
   c.done()
   for i,(k,z) in enumerate(zip(keys,common)):
    req(z<=len(k),'subtree common prefix');rows,t,ib=self.btree(refs[i],h-1,prefix+k[:z]);req(len(rows)==counts[i] and t==tree[i] and ib==ind[i],'child statistics');req(rows and rows[0][0]>=prefix+k and (i+1==len(keys) or rows[-1][0]<prefix+keys[i+1]),'child key range')
    out.extend(rows)
   return out,r.length+sum(tree),sum(ind)
  lengths=c.many(n);kinds=c.many(n);req(all(k in (0,1) for k in kinds),'value kind');indlen=[l for l,k in zip(lengths,kinds) if k];refs=iter(self.refs(c,len(indlen),files,lengths=indlen));ib=0
  for k,l,kind in zip(keys,lengths,kinds):
   if kind:
    r2=next(refs);v=self.get(r2);ib+=len(v);self.values[(r2.path,r2.offset,r2.length)]=sha(v)
   else:v=c.take(l)
   out.append((prefix+k,v))
  c.done();return out,r.length,ib
 def snapshot(self,g):
  h,r,n,t,ib,_=self.version[g]
  if r is None:req(n==t==ib==h==0,'empty root');return []
  out,tree,ind=self.btree(r,h);req(len(out)==n and tree==t and ind==ib,'root statistics');req(all(a[0]<b[0] for a,b in zip(out,out[1:])),'global order');return out
def main():
 import tensorstore as ts
 root=Path(sys.argv[1]);ret=[]
 for mode in ('single','numbered'):
  path=root/mode;d=DB(path);config=d.open();b={'driver':'file','path':str(path)+'/'}
  for g in sorted(d.version):
   rows=d.snapshot(g);store=ts.KvStore.open({'driver':'ocdbt','base':b,'version':g}).result();keys=sorted(store.list().result());req(keys==[k for k,v in rows],('external keys',mode,g));h=hashlib.sha256()
   for k,v in rows:req(store[k]==v,('value',mode,g,k));h.update(len(k).to_bytes(4,'little')+k+len(v).to_bytes(8,'little')+v)
   ret.append(dict(mode=mode,generation=g,keys=len(rows),bytes=sum(len(v) for k,v in rows),logical_identity=h.hexdigest(),exact=True))
  print(json.dumps(dict(mode=mode,config=config,metadata_frames=len(d.frames),indirect_extents=len(d.values),snapshots=[r for r in ret if r['mode']==mode],frames=[dict(path=p.decode(),offset=o,length=l,magic=m,sha256=s) for (p,o,l),(m,s) in sorted(d.frames.items())]),sort_keys=True))
if __name__=='__main__':main()
