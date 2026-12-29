import pathlib,sys,struct,hashlib,json,os,tempfile,subprocess
u16=lambda b,o:struct.unpack_from('<H',b,o)[0]
u32=lambda b,o:struct.unpack_from('<I',b,o)[0]
def lfn_sum(short):
 c=0
 for b in short:c=(((c&1)<<7)|(c>>1))+b&255
 return c
class FAT:
 def __init__(self,p):
  self.path=p;self.f=p.open('rb');self.size=p.stat().st_size;self.calls=0;self.bytes=0
  h=self.read(0,512);assert h[510:512]==b'\x55\xaa'
  self.bps=u16(h,11);self.spc=h[13];self.res=u16(h,14);self.nf=h[16];self.root_entries=u16(h,17);self.total=u16(h,19) or u32(h,32);self.fatsz=u16(h,22) or u32(h,36)
  assert self.bps in (512,1024,2048,4096) and self.spc and self.spc&(self.spc-1)==0 and self.res and self.nf>0 and self.fatsz and self.total*self.bps<=self.size
  self.root_sectors=(self.root_entries*32+self.bps-1)//self.bps;self.root_off=(self.res+self.nf*self.fatsz)*self.bps;self.data=self.res+self.nf*self.fatsz+self.root_sectors
  assert self.data<self.total
  self.clusters=(self.total-self.data)//self.spc;self.kind=12 if self.clusters<4085 else 16 if self.clusters<65525 else 32
  self.cs=self.bps*self.spc;self.root=u32(h,44) if self.kind==32 else 0
  assert (self.root_entries==0 and u16(h,22)==0) if self.kind==32 else self.root_entries>0
  self.flags=u16(h,40)if self.kind==32 else 0;self.active=self.flags&15 if self.flags&0x80 else 0;assert self.active<self.nf
  self.claimed=set();self.dir_slots=[];self.records=[]
 def read(self,off,n):
  assert off>=0 and n>=0 and off+n<=self.size;self.f.seek(off);b=self.f.read(n);assert len(b)==n;self.calls+=1;self.bytes+=n;return b
 def fat(self,n):
  assert 0<=n<=self.clusters+1
  at=n+n//2 if self.kind==12 else n*(self.kind//8);width=2 if self.kind!=32 else 4;assert at+width<=self.fatsz*self.bps
  vals=[]
  for i in ([self.active] if self.flags&0x80 else range(self.nf)):
   b=self.read((self.res+i*self.fatsz)*self.bps+at,width);v=int.from_bytes(b,'little')
   vals.append((v>>(4 if n&1 else 0))&0xfff if self.kind==12 else v&0x0fffffff if self.kind==32 else v)
  assert len(set(vals))==1;return vals[0]
 def chain(self,n):
  if n==0:return []
  seen=set();out=[];eoc={12:0xff8,16:0xfff8,32:0xffffff8}[self.kind]
  while True:
   assert 2<=n<=self.clusters+1 and n not in seen;seen.add(n);out.append(n);x=self.fat(n)
   if x>=eoc:return out
   assert x<eoc-7;n=x
 def block(self,n):
  assert 2<=n<=self.clusters+1;return (self.data+(n-2)*self.spc)*self.bps
 def claim(self,chain):
  for n in chain:assert n not in self.claimed;self.claimed.add(n)
 def regions(self,n):
  if self.kind!=32 and n==0:return [(self.root_off,self.root_entries*32)]
  chain=self.chain(n);self.claim(chain);return [(self.block(k),self.cs)for k in chain]
 def directory(self,n):
  current=[];pending=None;entries=[]
  for off,length in self.regions(n):
   b=self.read(off,length)
   for at in range(0,len(b),32):
    e=b[at:at+32];first=e[0];attr=e[11]
    if first==0:return entries
    self.dir_slots.append((off+at,attr,first))
    if first==0xe5:current=[];pending=None;continue
    if attr==0x0f:
     seq=first&0x1f;assert seq>=1 and seq<=20 and first&0xa0==0 and e[12]==0 and u16(e,26)==0
     if first&0x40:assert pending is None;pending=(seq,e[13]);current=[]
     assert pending is not None and seq==pending[0]-len(current) and e[13]==pending[1]
     current.append(e[1:11]+e[14:26]+e[28:32]);continue
    short=e[:11];raw=bytes([0xe5 if short[0]==5 else short[0]])+short[1:];name=raw[:8].rstrip(b' ').decode('cp437');ext=raw[8:].rstrip(b' ').decode('cp437')
    if e[12]&8:name=name.lower()
    if e[12]&16:ext=ext.lower()
    alias=name+('.'+ext if ext else '')
    if pending:
     assert len(current)==pending[0] and lfn_sum(short)==pending[1];raw=b''.join(reversed(current));words=struct.unpack(f'<{len(raw)//2}H',raw)
     if 0 in words:
      z=words.index(0);assert all(k==0xffff for k in words[z+1:]);raw=raw[:z*2]
     else:assert 0xffff not in words
     name=raw.decode('utf-16le');assert name and len(raw)//2<=255 and '/' not in name and '\0' not in name
    else:name=alias
    current=[];pending=None
    if attr&8:continue # volume label is not a file
    start=u16(e,26)+(u16(e,20)<<16 if self.kind==32 else 0);size=u32(e,28)
    if alias in ('.','..'):continue
    assert name and '/'not in name
    entries.append(dict(name=name,alias=alias,attr=attr,start=start,size=size,directory=bool(attr&16),entry=off+at))
  assert pending is None
  return entries
 def walk(self,n,path):
  es=self.directory(n);assert len({x['name'] for x in es})==len(es)
  for e in es:
   name=path+'/'+e['name'] if path else e['name'];r=dict(e,path=name)
   if e['directory']:
    self.records.append(r);self.walk(e['start'],name)
   else:
    ch=self.chain(e['start']);self.claim(ch);assert len(ch)*self.cs>=e['size'];h=hashlib.sha256();left=e['size'];runs=0;last=None
    for k in ch:
     if last is None or k!=last+1:runs+=1
     last=k;q=min(left,self.cs)
     if q:h.update(self.read(self.block(k),q));left-=q
    assert not left;r.update(sha=h.hexdigest(),clusters=len(ch),runs=runs);self.records.append(r)
 def report(self):
  self.walk(self.root,'');return dict(format=self.kind,bps=self.bps,cluster=self.cs,records=self.records,read_bytes=self.bytes,calls=self.calls)
base=pathlib.Path(sys.argv[1]);d=base/'zs-fat3431';tool=base/'zs-fat3429/root';env=dict(os.environ,PATH=f'{tool}/usr/bin:{tool}/usr/sbin:'+os.environ['PATH'],LC_ALL='C.UTF-8')
m=json.load(open('/tmp/zs-resume/studies/3431/out/result.json'));receipts=[]
for p in [base/'zs-fat3429/fat12.raw',*[d/x['file']for x in m['receipts']]]:
 fs=FAT(p);r=fs.report()
 for row in r['records']:
  if row['directory']:continue
  with tempfile.TemporaryDirectory(dir=d)as t:
   out=pathlib.Path(t)/'out';subprocess.run(['mcopy','-i',str(p),'::/'+row['path'],str(out)],env=env,capture_output=True,check=True)
   assert hashlib.sha256(out.read_bytes()).hexdigest()==row['sha'] and out.stat().st_size==row['size']
 if p.name!='fat12.raw':
  e=next(x for x in m['receipts']if x['file']==p.name);assert r['format']==e['format']
  for row in e['rows']:
   y=next(x for x in r['records'] if x['path']==row['path']);assert y['sha']==row['sha'] and y['size']==row['size']
 receipts.append(dict(r,file=p.name))
print(json.dumps(dict(receipts=receipts),indent=2,ensure_ascii=False))
