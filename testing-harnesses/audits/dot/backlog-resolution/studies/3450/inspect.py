import pathlib,sys,struct,json,hashlib,collections
root=pathlib.Path(sys.argv[1]);manifest=json.load(open(sys.argv[2]));expected={r['path']:r for r in manifest['namespace']}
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
  assert self.incompat in (0,4) and u16(b,84)==0;chk=bytearray(self.rd(1024,self.bl-1024));chk[4:8]=bytes(4);assert crc(chk)==u32(b,4)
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
   nm,idx,value=h[0],h[1],u16(h,2);name={1:'user.',2:'system.posix_acl_access',3:'system.posix_acl_default',4:'trusted.',6:'security.'}[idx]+data[:nm].decode();assert len(data)==nm+value;assert name not in out;out[name]=sha(data[nm:]);return (4+nm+value+3)&~3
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
 def report(self):
  result=[];seen=set();counts=collections.Counter()
  def walk(nid,path=''):
   n=self.inode(nid);kind=n['mode']&0xf000;counts[str(n['layout'])]+=1
   if path:
    e=expected[path];assert n['mode']&0xfff==e['mode'];assert n['uid']==n['gid']==0 and n['mtime']==1610000000 and n['nsec']==0
    xs=self.xattrs(n);assert xs==e.get('xattrs',{})
    if kind==0x8000:assert e['kind']=='file' and n['size']==e['size'] and sha(self.data(n))==e['sha']
    elif kind==0xa000:assert e['kind']=='link' and self.data(n).decode()==e['target']
    else:assert kind==0x4000 and e['kind']=='dir'
    result.append(dict(path=path,nid=nid,layout=n['layout'],inode_size=n['inode_size'],links=n['links'],mode=n['mode'],size=n['size'],attr_bytes=n['attr'],sha=e.get('sha'),kind=e['kind']))
   if kind==0x4000:
    assert nid not in seen;seen.add(nid)
    for name,child,typ in self.listdir(n):
     childnode=self.inode(child);assert typ=={0x8000:1,0x4000:2,0xa000:7}[childnode['mode']&0xf000];walk(child,path+'/'+name if path else name)
  walk(self.root);assert len(result)==len(expected);assert set(x['path']for x in result)==set(expected)
  rows=sorted(result,key=lambda r:r['path']);assert next(r['nid']for r in rows if r['path']=='large.bin')==next(r['nid']for r in rows if r['path']=='nested/hard.bin')
  return dict(block=self.bl,root=self.root,compat=self.compat,incompat=self.incompat,layout_counts=counts,records=len(rows),namespace_sha=sha(json.dumps(rows,sort_keys=True,separators=(',',':'),ensure_ascii=False).encode()),selected=[r for r in rows if not r['path'].startswith('many/') or r['path'] in ('many/entry-0000.txt','many/entry-0599.txt','many/entry-1199.txt')])
out=[]
for m in manifest['producers']:
 if m['profile']=='lz4':continue
 p=root/m['file'];assert sha(p.read_bytes())==m['wire_sha'];x=EROFS(p);q=x.report();q['file']=m['file'];q['wire_sha']=m['wire_sha'];x.f.close();out.append(q)
print(json.dumps(dict(receipts=out),indent=2,ensure_ascii=False))
