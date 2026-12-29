"""Read-only ext2/ext4 reference; no mount, namespace path writes or journal replay."""
import hashlib,struct,pathlib,json,os,sys,tempfile,subprocess
U16=lambda b,o:struct.unpack_from('<H',b,o)[0]
U32=lambda b,o:struct.unpack_from('<I',b,o)[0]
LE=lambda x:struct.pack('<I',x)
T=[]
for i in range(256):
 c=i
 for _ in range(8):c=(c>>1)^0x82f63b78 if c&1 else c>>1
 T.append(c)
def crc(c,b):
 for x in b:c=T[(c^x)&255]^(c>>8)
 return c
class Image:
 def __init__(self,p):
  self.p=p;self.f=p.open('rb');self.read_bytes=0;self.calls=0;self.sb=self.read(1024,1024);s=self.sb
  assert U16(s,56)==0xef53 and U16(s,58)&1
  self.nino=U32(s,0);self.first=U32(s,20);self.bs=1024<<U32(s,24);self.bpg=U32(s,32);self.ipg=U32(s,40);self.insz=U16(s,88);self.comp,self.inc,self.ro=struct.unpack_from('<III',s,92)
  # Initial qualified profile: actual ext2/default clean ext4; no meta_bg, bigalloc, inline/encrypt, active journal or unresolved orphan.
  assert self.inc&~0x22c2==0 and self.ro&~0x46b==0 and not self.inc&4 and U32(s,0xe8)==0
  self.blocks=U32(s,4)+(U32(s,0x150)<<32 if self.inc&0x80 else 0)
  self.groups=(self.blocks-self.first+self.bpg-1)//self.bpg;self.ds=U16(s,254) if self.inc&0x80 else 32
  assert self.bs in (1024,2048,4096,8192,16384,32768,65536) and 128<=self.insz<=self.bs and self.bs%self.insz==0 and self.blocks*self.bs<=p.stat().st_size
  self.csum=bool(self.ro&0x400);self.seed=U32(s,0x270) if self.inc&0x2000 else crc(0xffffffff,s[104:120])
  if self.csum:assert s[0x175]==1 and crc(0xffffffff,s[:1020])==U32(s,1020)
  self.gcache={};self.icache={};self.bitmap={};self.nodes=0;self.records=[]
 def read(self,o,n):
  assert o>=0 and n>=0 and o+n<=self.p.stat().st_size
  self.f.seek(o);x=self.f.read(n);assert len(x)==n;self.read_bytes+=n;self.calls+=1;return x
 def block(self,b):
  assert self.first<=b<self.blocks;return self.read(b*self.bs,self.bs)
 def group(self,g):
  assert 0<=g<self.groups
  if g in self.gcache:return self.gcache[g]
  d=self.read((self.first+1)*self.bs+g*self.ds,self.ds)
  if self.csum:
   x=bytearray(d);x[30:32]=bytes(2);assert crc(crc(self.seed,LE(g)),x)&65535==U16(d,30)
  val=lambda lo,hi:U32(d,lo)+(U32(d,hi)<<32 if self.ds>=64 else 0)
  x=(val(0,32),val(4,36),val(8,40),d)
  assert all(self.first<=a<self.blocks for a in x[:3])
  self.gcache[g]=x;return x
 def allocated(self,g,is_inode,index):
  key=(g,is_inode)
  if key not in self.bitmap:
   bb,ib,it,d=self.group(g);b=self.block(ib if is_inode else bb)
   bits=self.ipg if is_inode else self.bpg
   if self.csum:
    expected=U16(d,26 if is_inode else 24)+(U16(d,58 if is_inode else 56)<<16 if self.ds>=64 else 0)
    assert crc(self.seed,b[:(bits+7)//8])& (0xffffffff if self.ds>=64 else 65535)==expected
   self.bitmap[key]=b
  b=self.bitmap[key];assert b[index//8]&(1<<(index%8))
 def data_block(self,n):
  self.allocated((n-self.first)//self.bpg,False,(n-self.first)%self.bpg);return self.block(n)
 def inode(self,n):
  if n in self.icache:return self.icache[n]
  assert 1<=n<=self.nino;g,i=divmod(n-1,self.ipg);self.allocated(g,True,i);_,_,it,_=self.group(g);x=self.read(it*self.bs+i*self.insz,self.insz)
  mode=U16(x,0);kind=mode&0xf000;assert kind in (0x4000,0x8000,0xa000) and U16(x,26)>0
  seed=crc(crc(self.seed,LE(n)),x[100:104])
  if self.csum:
   b=bytearray(x);lo=U16(b,124);b[124:126]=bytes(2);hi=self.insz>128 and U16(b,128)>=4
   want=lo+(U16(b,130)<<16 if hi else 0)
   if hi:b[130:132]=bytes(2)
   assert crc(seed,b)&(0xffffffff if hi else 65535)==want
  size=U32(x,4)+(U32(x,108)<<32 if kind==0x8000 else 0);flags=U32(x,32)
  assert flags&~0x81000==0 # no htree/inline data in initial panel
  r=dict(n=n,mode=mode,kind=kind,size=size,flags=flags,seed=seed,raw=x,links=U16(x,26))
  self.icache[n]=r;return r
 def mappings(self,r):
  x=r['raw'];needed=(r['size']+self.bs-1)//self.bs;result=[];seen=set()
  def add(k,n,length=1,unwritten=False):
   assert k>=0 and length>0 and (not result or k>=result[-1][0]+result[-1][2])
   if k>=needed:return
   length=min(length,needed-k)
   if n:assert self.first<=n and n+length<=self.blocks
   result.append((k,n,length,unwritten))
  if r['flags']&0x80000:
   def node(b,depth=None,root=False):
    assert U16(b,0)==0xf30a;entries,maximum,dep=struct.unpack_from('<HHH',b,2);assert entries<=maximum and 12+12*maximum<=len(b) and dep<=5 and (depth is None or depth==dep)
    if self.csum and not root:
     end=12+12*maximum;assert end+4<=len(b) and crc(r['seed'],b[:end])==U32(b,end)
    last=-1
    for i in range(entries):
     z=b[12+i*12:24+i*12];k=U32(z,0);assert k>last;last=k
     if dep:
      n=U32(z,4)+(U16(z,8)<<32);assert n not in seen;seen.add(n);self.nodes+=1;node(self.data_block(n),dep-1)
     else:
      length=U16(z,4);n=U32(z,8)+(U16(z,6)<<32);assert length>0;add(k,n,length-32768 if length>32768 else length,length>32768)
   node(x[40:100],root=True)
  else:
   p=struct.unpack_from('<15I',x,40);fan=self.bs//4
   for i,n in enumerate(p[:12]):
    if i<needed and n:add(i,n)
   def indirect(n,k,level):
    if not n or k>=needed:return
    assert n not in seen;seen.add(n);self.nodes+=1
    b=self.data_block(n);span=fan**(level-1)
    for j,z in enumerate(struct.unpack(f'<{fan}I',b)):
     at=k+j*span
     if at>=needed:break
     if level==1:
      if z:add(at,z)
     else:indirect(z,at,level-1)
   start=12
   for level in (1,2,3):indirect(p[11+level],start,level);start+=fan**level
  return result
 def chunks(self,r):
  acl=U32(r['raw'],104);blocks=U32(r['raw'],28)
  if acl: self.allocated((acl-self.first)//self.bpg,False,(acl-self.first)%self.bpg)
  if r['kind']==0xa000 and blocks==(self.bs//512 if acl else 0) and r['size']<=60:
   yield r['raw'][40:40+r['size']],False;return
  at=0;length=r['size'];zeros=bytes(self.bs)
  for k,n,c,uw in self.mappings(r):
   while at<k*self.bs:
    z=min(self.bs,length-at);yield zeros[:z],True;at+=z
   for i in range(c):
    z=min(self.bs,length-at)
    if uw:
     self.allocated((n+i-self.first)//self.bpg,False,(n+i-self.first)%self.bpg);yield zeros[:z],True
    else:yield self.data_block(n+i)[:z],False
    at+=z
  while at<length:
   z=min(self.bs,length-at);yield zeros[:z],True;at+=z
 def directory(self,r):
  entries=[]
  for b,hole in self.chunks(r):
   assert not hole and len(b)==self.bs
   end=len(b)
   if self.csum:
    assert struct.unpack_from('<IHBB',b,end-12)==(0,12,0,0xde)
    assert crc(r['seed'],b[:end-12])==U32(b,end-4);end-=12
   at=0
   while at<end:
    n=U32(b,at);rec=U16(b,at+4);name=b[at+6];kind=b[at+7]
    assert rec>=8 and rec%4==0 and at+rec<=len(b) and name<=rec-8
    if n:
     assert at+rec<=end;raw=b[at+8:at+8+name];assert raw and b'/' not in raw and b'\0' not in raw;entries.append((raw.decode(),n,kind))
    at+=rec
   assert at==end
  return entries
 def walk(self,n,path,parent,anc):
  r=self.inode(n);kind=r['kind'];record=dict(path=path,inode=n,kind=kind,size=r['size'],links=r['links'])
  if kind==0x4000:
   assert n not in anc;es=self.directory(r);assert len({x[0] for x in es})==len(es)
   assert next(x[1] for x in es if x[0]=='.')==n and next(x[1] for x in es if x[0]=='..')==parent
   self.records.append(record)
   for name,ch,k in sorted(es):
    if name in ('.','..'):continue
    cr=self.inode(ch);assert k=={0x4000:2,0x8000:1,0xa000:7}[cr['kind']]
    self.walk(ch,path.rstrip('/')+'/'+name,n,anc|{n})
  else:
   h=hashlib.sha256();holes=0
   for b,zero in self.chunks(r):h.update(b);holes+=len(b) if zero else 0
   record.update(sha=h.hexdigest(),holes=holes)
   self.records.append(record)
 def report(self):
  self.walk(2,'/',2,set())
  return dict(file=self.p.name,block=self.bs,inode=self.insz,checksum=self.csum,groups=self.groups,records=self.records,read_bytes=self.read_bytes,read_calls=self.calls,indirect_or_extent_nodes=self.nodes)
base=pathlib.Path(sys.argv[1]);p=base/'zs-extfs3390/extent-htree.img';m=json.load(open('/tmp/zs-resume/studies/3390/out/result.json'))['receipt']
x=Image(p);f=x.inode(m['fragment_inode']);h=hashlib.sha256();sparse=0
for body,hole in x.chunks(f):h.update(body);sparse+=len(body) if hole else 0
assert h.hexdigest()==m['fragment_sha'] and sparse==1<<20
d=x.inode(m['directory_inode']);blocks=[b for b,hole in x.chunks(d) if not hole];assert len(blocks)*x.bs==d['size']
root=blocks[0];assert U32(root,0)==d['n'] and U16(root,4)==12 and root[8:9]==b'.' and root[20:22]==b'..' and U32(root,24)==0 and root[29]==8 and root[31]==0
nodes={0};leaves=[];names=[];maxdepth=root[30];assert maxdepth<=2
def index(b,off):
 limit,count=struct.unpack_from('<HH',b,off);assert 1<=count<=limit and off+limit*8+8==x.bs
 tail=off+limit*8;assert U32(b,tail)==0
 actual=crc(crc(d['seed'],b[:off+count*8]),b[tail:tail+4]+bytes(4))
 assert actual==U32(b,tail+4),(hex(actual),hex(U32(b,tail+4)))
 out=[];last=0
 for i in range(count):
  hash=0 if i==0 else U32(b,off+i*8);k=U32(b,off+i*8+4);assert hash>=last and k>0 and k<len(blocks);last=hash;out.append((hash,k))
 return out
def walk(b,off,depth):
 for hv,k in index(b,off):
  assert k not in nodes;nodes.add(k)
  if depth:
   z=blocks[k];assert U32(z,0)==0 and U16(z,4)==x.bs and z[6:8]==bytes(2);walk(z,8,depth-1)
  else:leaves.append((hv,k))
walk(root,32,maxdepth)
assert nodes==set(range(len(blocks)))
for hv,k in leaves:
 b=blocks[k];end=len(b)-12;assert struct.unpack_from('<IHBB',b,end)==(0,12,0,0xde) and crc(d['seed'],b[:end])==U32(b,end+8)
 at=0
 while at<end:
  n=U32(b,at);rec=U16(b,at+4);l=b[at+6];kind=b[at+7];assert rec>=8 and rec%4==0 and at+rec<=end and l<=rec-8
  if n:
   name=b[at+8:at+8+l].decode();assert name not in ('.','..') and kind==1
   inode=x.inode(n);assert inode['kind']==0x8000 and inode['size']==0
   names.append(name)
  at+=rec
assert len(set(names))==m['names'] and hashlib.sha256('\n'.join(sorted(names)).encode()).hexdigest()==m['name_sha']
print(json.dumps(dict(wire_sha=m['wire_sha'],fragment_sha=h.hexdigest(),holes=sparse,extent_nodes=x.nodes,htree_depth=maxdepth,index_blocks=len(nodes)-len(leaves),leaf_blocks=len(leaves),names=len(names),name_sha=m['name_sha'],reads=x.calls,read_bytes=x.read_bytes),indent=2))
