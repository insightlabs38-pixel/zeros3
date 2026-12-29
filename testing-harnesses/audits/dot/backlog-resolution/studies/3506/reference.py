import pathlib,sys,struct,json,hashlib,collections,os,stat,subprocess
u16=lambda b,i:struct.unpack_from('<H',b,i)[0]
u32=lambda b,i:struct.unpack_from('<I',b,i)[0]
u64=lambda b,i:struct.unpack_from('<Q',b,i)[0]
sha=lambda b:hashlib.sha256(b).hexdigest()
def crc(b):
 c=0xffffffff
 for z in b:
  c^=z
  for _ in range(8):c=(c>>1)^(0x82f63b78 if c&1 else 0)
 return c
class EROFS:
 def __init__(self,p):
  self.f=p.open('rb');self.size=p.stat().st_size;b=self.rd(1024,128);assert u32(b,0)==0xe0f5e1e2
  self.bl=1<<b[12];self.meta=u32(b,40)*self.bl;self.xbase=u32(b,44)*self.bl;self.root=u16(b,14);self.compat=u32(b,8);self.incompat=u32(b,80);self.epoch=u64(b,24);self.nsec=u32(b,32);self.ino_count=u64(b,16)
  assert self.incompat in (0,4) and u16(b,84)==0;chk=bytearray(self.rd(1024,self.bl-1024));chk[4:8]=bytes(4);assert not (self.compat&1) or crc(chk)==u32(b,4)
 def rd(self,o,n):assert 0<=o<=self.size and 0<=n<=self.size-o;self.f.seek(o);b=self.f.read(n);assert len(b)==n;return b
 def inode(self,nid):
  off=self.meta+32*nid;b=self.rd(off,32);fmt=u16(b,0);extended=fmt&1;layout=(fmt>>1)&7;assert layout in (0,2,4) and fmt&~15==0
  ix=u16(b,2);xlen=0 if ix==0 else 12+4*(ix-1)
  if extended:
   b=self.rd(off,64);size=u64(b,8);uid=u32(b,24);gid=u32(b,28);mtime=u64(b,32);ns=u32(b,40);links=u32(b,44);isz=64
  else:size=u32(b,8);uid=u16(b,24);gid=u16(b,26);mtime=self.epoch;ns=self.nsec;links=u16(b,6);isz=32
  return dict(nid=nid,layout=layout,inode_size=isz,size=size,mode=u16(b,4),uid=uid,gid=gid,mtime=mtime,nsec=ns,links=links,u=u32(b,16),off=off,attr=xlen,tail=off+isz+xlen)
 def xattrs(self,n):
  if n['attr']==0:return {}
  b=self.rd(n['off']+n['inode_size'],n['attr']);assert len(b)>=12;shared=b[4];assert 12+4*shared<=len(b);out={}
  def ent(h,data):
   nm,idx,value=h[0],h[1],u16(h,2);name={1:'user.',2:'system.posix_acl_access',3:'system.posix_acl_default',4:'trusted.',6:'security.'}[idx]+data[:nm].decode();assert len(data)==nm+value;assert name not in out;out[name]=data[nm:];return (4+nm+value+3)&~3
  for i in range(shared):
   p=self.xbase+4*u32(b,12+i*4);h=self.rd(p,4);ent(h,self.rd(p+4,h[0]+u16(h,2)))
  at=12+4*shared
  while at<len(b):
   h=b[at:at+4];l=h[0]+u16(h,2);at+=ent(h,b[at+4:at+4+l])
  assert at==len(b);return out
 def data(self,n):
  sz=n['size'];u=n['u'];layout=n['layout'];tail=n['tail']
  if sz==0:return b''
  if layout==0:return self.rd(u*self.bl,sz)
  if layout==2:
   full=sz//self.bl*self.bl;r=sz-full;assert r and tail%self.bl+r<=self.bl;return (self.rd(u*self.bl,full)if full else b'')+self.rd(tail,r)
  assert layout==4 and u&~31==0;chunk=self.bl<<(u&31);data=bytearray()
  for at in range(0,sz,chunk):
   start=u32(self.rd(tail+4*(at//chunk),4),0);z=min(chunk,sz-at);data.extend(bytes(z)if start==0xffffffff else self.rd(start*self.bl,z))
  return bytes(data)
 def listdir(self,n):
  d=self.data(n);old=b'';out=[]
  for pos in range(0,len(d),self.bl):
   b=d[pos:pos+self.bl];names=u16(b,8);assert names%12==0 and 0<names<=len(b);cnt=names//12
   for i in range(cnt):
    j=12*i;o=u16(b,j+8);end=u16(b,j+20)if i+1<cnt else len(b);name=b[o:end].split(b'\0',1)[0]if i+1==cnt else b[o:end];assert names<=o<end<=len(b)and name>old and b[j+11]==0;old=name
    if name in (b'.',b'..'):continue
    out.append((name.decode(),u64(b,j),b[j+10]))
  return out
base=pathlib.Path(sys.argv[1]);d=base/'zs-composefs3503';fv=base/'zs-fsverity3499/root';env=dict(os.environ,LD_LIBRARY_PATH=str(fv/'usr/lib/x86_64-linux-gnu'))
def measure(p):
 out=subprocess.check_output([str(fv/'usr/bin/fsverity'),'digest',str(p)],env=env,text=True)
 return out.split()[0].split(':')[-1]
results=[];sets=[];verified={}
for tag,source in [('original',base/'zs-erofs3448/source'),('holdout',base/'zs-erofs3448/hybrid3495-holdout')]:
 p=d/f'{tag}-a.cfs';x=EROFS(p);assert p.read_bytes()[:4]==bytes.fromhex('9a6278d0')
 root_digest=measure(p);assert root_digest==pathlib.Path(__file__).parent.parent.joinpath('3503/out',f'{tag}-digest.txt').read_text().strip()
 seen=[];objects=set();logical=0;inline=0;external=0;attrs=0;metacopy=0;hardlinks={};source_links={};whiteouts=set()
 def walk(nid,name):
  global logical,inline,external,attrs,metacopy
  n=x.inode(nid);q=source/name;st=q.lstat();assert n['mode']==st.st_mode and n['uid']==st.st_uid and n['gid']==st.st_gid,(name,n,st)
  xs=x.xattrs(n);user={k:v for k,v in xs.items() if k.startswith('user.') and not k.startswith('user.overlay.')}
  orig={k:os.getxattr(q,k)for k in os.listxattr(q)if k.startswith('user.')}if not q.is_symlink()else {};assert user==orig,(name,user.keys(),orig.keys());attrs+=len(orig)
  kind=stat.S_IFMT(st.st_mode)
  if kind==stat.S_IFDIR:
   for z,child,typ in x.listdir(n):
    inode=x.inode(child)
    if name=='' and len(z)==2 and all(c in '0123456789abcdef'for c in z) and inode['mode']&0xf000==0x2000 and inode['u']==0 and inode['size']==0:
     whiteouts.add(z);continue
    walk(child,(name+'/'+z).lstrip('/'))
  elif kind==stat.S_IFLNK:assert x.data(n)==os.fsencode(os.readlink(q))
  elif kind==stat.S_IFREG:
   assert n['size']==st.st_size;logical+=st.st_size;hardlinks[name]=nid;source_links[name]=st.st_ino
   if 'trusted.overlay.metacopy'in xs:
    h=xs['trusted.overlay.metacopy'];assert len(h)==36 and h[:4]==bytes([0,36,0,1])
    redirect=xs['trusted.overlay.redirect'].decode();digest=h[4:].hex();assert redirect=='/'+digest[:2]+'/'+digest[2:];obj=d/'objects'/redirect[1:];assert obj.stat().st_size==st.st_size
    if digest not in verified:verified[digest]=measure(obj)
    assert verified[digest]==digest and sha(obj.read_bytes())==sha(q.read_bytes());objects.add(redirect[1:]);metacopy+=1;external+=st.st_size
   else:assert x.data(n)==q.read_bytes();inline+=st.st_size
  else:raise AssertionError((name,kind))
  seen.append(name)
 walk(x.root,'');assert set(seen)=={''}|{str(q.relative_to(source))for q in source.rglob('*')}
 assert whiteouts=={f'{i:02x}'for i in range(256)};official=set((d/f'{tag}.objects').read_text().splitlines());assert objects==official
 logical_objects=sum((d/'objects'/z).stat().st_size for z in objects);allocated=sum((d/'objects'/z).stat().st_blocks*512 for z in objects)
 # Producer directory walk does not preserve the original inode alias.
 same_source=source_links['large.bin']==source_links['nested/hard.bin'];same_image=hardlinks['large.bin']==hardlinks['nested/hard.bin']
 results.append(dict(profile=tag,metadata_size=p.stat().st_size,metadata_sha=sha(p.read_bytes()),fsverity_digest=root_digest,paths=len(seen)-1,inline_regular_bytes=inline,external_path_bytes=external,logical_path_bytes=logical,external_objects=len(objects),unique_object_bytes=logical_objects,object_allocated_bytes=allocated,xattrs=attrs,metacopy_paths=metacopy,source_hardlink=same_source,image_hardlink=same_image,root_whiteouts=len(whiteouts)));sets.append(objects)
 x.f.close()
print(json.dumps(dict(rows=results,shared_objects=len(sets[0]&sets[1]),new_objects=len(sets[1]-sets[0]),all_verified_unique=len(verified)),indent=2))
