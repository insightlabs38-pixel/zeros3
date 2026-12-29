import pathlib,sys,struct,json,hashlib,zlib,lzma,ctypes,os,stat,collections
base=pathlib.Path(sys.argv[1]);d=base/'zs-squashfs3511';ref=json.load(open(pathlib.Path(__file__).parent.parent/'3511/out/result.json'))
zt=ctypes.CDLL('libzstd.so.1');zt.ZSTD_decompress.restype=ctypes.c_size_t;zt.ZSTD_decompress.argtypes=[ctypes.c_void_p,ctypes.c_size_t,ctypes.c_void_p,ctypes.c_size_t];zt.ZSTD_isError.argtypes=[ctypes.c_size_t];zt.ZSTD_isError.restype=ctypes.c_uint
lz=ctypes.CDLL('liblz4.so.1');lz.LZ4_decompress_safe.argtypes=[ctypes.c_void_p,ctypes.c_void_p,ctypes.c_int,ctypes.c_int];lz.LZ4_decompress_safe.restype=ctypes.c_int
sha=lambda b:hashlib.sha256(b).hexdigest()
def unpack(fmt,b):return struct.unpack('<'+fmt,b)
class Cursor:
 def __init__(self,v,off,at=0):self.v,self.off,self.at=v,off,at
 def take(self,n):
  out=bytearray()
  while n:
   b,nextoff=self.v.meta(self.off);assert self.at<=len(b)
   if self.at==len(b):self.off,self.at=nextoff,0;continue
   k=min(n,len(b)-self.at);out+=b[self.at:self.at+k];self.at+=k;n-=k
  return bytes(out)
 def get(self,fmt):return unpack(fmt,self.take(struct.calcsize('<'+fmt)))
class SQ:
 def __init__(self,p):
  self.raw=p.read_bytes();self.cache={};self.stats=collections.Counter();self.fragcache={}
  magic,self.inodes,mtime,self.block,self.fragments,self.codec,blog,self.flags,self.ids,major,minor,self.root,self.used,self.idtab,self.xtab,self.itab,self.dtab,self.ftab,self.ltab=unpack('5I6H8Q',self.raw[:96])
  assert magic==0x73717368 and major==4 and minor==0 and self.block==1<<blog and self.used<=len(self.raw)
 def read(self,off,n):assert 0<=off<=self.used and 0<=n<=self.used-off;return self.raw[off:off+n]
 def decode(self,p,maxsize):
  if self.codec==1:o=zlib.decompress(p)
  elif self.codec==4:o=lzma.decompress(p)
  elif self.codec in (5,6):
   b=ctypes.create_string_buffer(maxsize);n=lz.LZ4_decompress_safe(p,b,len(p),maxsize)if self.codec==5 else zt.ZSTD_decompress(b,maxsize,p,len(p))
   assert n>=0 and (self.codec==5 or not zt.ZSTD_isError(n));o=b.raw[:n]
  else:raise ValueError(self.codec)
  assert len(o)<=maxsize;return o
 def meta(self,off):
  if off not in self.cache:
   w,=unpack('H',self.read(off,2));n=w&0x7fff;assert 0<n<=8192;b=self.read(off+2,n);o=b if w&0x8000 else self.decode(b,8192);assert 0<len(o)<=8192
   self.cache[off]=(o,off+2+n);self.stats['metadata_physical']+=2+n;self.stats['metadata_blocks']+=1
  return self.cache[off]
 def cursor(self,table,ref):return Cursor(self,table+(ref>>16),ref&65535)
 def table(self,offset,ordinal,width):
  per=8192//width;pos,=unpack('Q',self.read(offset+8*(ordinal//per),8));b,_=self.meta(pos);at=(ordinal%per)*width;assert at+width<=len(b);return b[at:at+width]
 def id(self,i):assert i<self.ids;return unpack('I',self.table(self.idtab,i,4))[0]
 def inode(self,ref):
  c=self.cursor(self.itab,ref);ty,mode,uid,gid,mtime,num=c.get('HHHHII');a=dict(ty=ty,mode=mode,uid=self.id(uid),gid=self.id(gid),mtime=mtime,num=num,attr=0xffffffff,ref=ref)
  if ty==1:start,links,size,off,parent=c.get('IIHHI');a.update(start=start,links=links,size=size,off=off)
  elif ty==8:links,size,start,parent,index,off,attr=c.get('IIIIHHI');a.update(start=start,links=links,size=size,off=off,attr=attr)
  elif ty in (2,9):
   if ty==2:start,frag,off,size=c.get('IIII');links=1;sparse=0;attr=0xffffffff
   else:start,size,sparse,links,frag,off,attr=c.get('QQQIIII')
   count=size//self.block+int(frag==0xffffffff and size%self.block!=0);blocks=list(c.get('I'*count))if count else []
   a.update(start=start,size=size,sparse=sparse,links=links,frag=frag,off=off,attr=attr,blocks=blocks)
  elif ty in (3,10):
   links,n=c.get('II');target=c.take(n);attr=c.get('I')[0]if ty==10 else 0xffffffff;a.update(links=links,size=n,target=target,attr=attr)
  else:raise ValueError(('type',ty))
  return a
 def directory(self,n):
  if n['size']<=3:return []
  c=Cursor(self,self.dtab+n['start'],n['off']);remain=n['size']-3;rows=[]
  while remain:
   count,start,num=c.get('III');remain-=12;assert count<256
   for _ in range(count+1):
    off,delta,ty,size=c.get('HhHH');name=c.take(size+1);remain-=8+len(name);assert remain>=0 and b'/'not in name and b'\0'not in name
    rows.append((name.decode(),(start<<16)|off,ty,num+delta))
  assert [r[0].encode()for r in rows]==sorted(r[0].encode()for r in rows);return rows
 def data_block(self,off,w,maxsize):
  n=w&0xffffff;assert w&~0x1ffffff==0 and n>0
  p=self.read(off,n);return p if w&0x1000000 else self.decode(p,maxsize)
 def file(self,n):
  at=n['start'];logical=0;hole=0;h=hashlib.sha256()
  for w in n['blocks']:
   k=min(self.block,n['size']-logical)
   if not w:o=bytes(k);hole+=k;self.stats['hole_blocks']+=1
   else:o=self.data_block(at,w,self.block);at+=w&0xffffff;self.stats['file_data_read_bytes']+=w&0xffffff
   assert len(o)==k;logical+=k;h.update(o)
  if n['frag']!=0xffffffff:
   f=n['frag'];assert f<self.fragments;k=n['size']-logical
   if f not in self.fragcache:
    o,w,res=unpack('QII',self.table(self.ftab,f,16));assert res==0;self.fragcache[f]=self.data_block(o,w,self.block);self.stats['fragment_physical']+=w&0xffffff
   o=self.fragcache[f][n['off']:n['off']+k];assert len(o)==k;h.update(o);logical+=k;self.stats['fragment_files']+=1
  assert logical==n['size'];return h.hexdigest(),hole
 def xattrs(self,n):
  a=n['attr'];out={}
  if a==0xffffffff:return out
  start,count,res=unpack('QII',self.read(self.xtab,16));assert a<count and res==0
  ref,kvs,size=unpack('QII',self.table(self.xtab+16,a,16));c=self.cursor(start,ref)
  for _ in range(kvs):
   ty,nm=c.get('HH');name={0:'user.',1:'trusted.',2:'security.'}[ty&255]+c.take(nm).decode();nn,=c.get('I');v=c.take(nn)
   if ty&256:
    assert nn==8;ref,=unpack('Q',v);r=self.cursor(start,ref);nn,=r.get('I');v=r.take(nn)
   assert name not in out;out[name]=v
  return out
results=[]
for p in ref['rows']:
 q=d/f"{p['name']}-a.sqfs";v=SQ(q);assert sha(v.raw)==p['wire_sha'];root=base/'zs-erofs3448'/p['source'];seen=[];links={};logical=0;holes=0
 def walk(ref,name):
  global logical,holes
  n=v.inode(ref);f=root/name;s=f.lstat();assert n['mode']==stat.S_IMODE(s.st_mode) and n['mtime']==1610000000 and n['uid']==n['gid']==0,(name,n)
  attrs={k:os.getxattr(f,k)for k in os.listxattr(f)}if not f.is_symlink()else {};assert v.xattrs(n)==attrs,(name,v.xattrs(n).keys(),attrs.keys())
  if n['ty'] in (1,8):
   assert f.is_dir()
   for short,r,ty,num in v.directory(n):
    child=v.inode(r);assert child['num']==num and (child['ty']-7 if child['ty']>=8 else child['ty'])==ty;walk(r,(name+'/'+short).lstrip('/'))
  elif n['ty'] in (2,9):
   h,z=v.file(n);assert n['size']==s.st_size and h==sha(f.read_bytes()),name;logical+=n['size'];holes+=z;links[name]=ref
  elif n['ty'] in (3,10):assert n['target']==os.fsencode(os.readlink(f)),name
  seen.append(name)
 walk(v.root,'');assert len(seen)==p['paths']+1 and set(seen)=={''}|{str(x.relative_to(root))for x in root.rglob('*')};assert links['large.bin']==links['nested/hard.bin'] and links['repeat.bin']!=links['same.bin']
 results.append(dict(name=p['name'],paths=len(seen)-1,logical_path_bytes=logical,logical_holes=holes,stats=dict(v.stats),actual_fragment_count=v.fragments))
print(json.dumps(dict(rows=results),indent=2))
