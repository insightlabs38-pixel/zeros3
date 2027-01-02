"""Actual ZIP producer canonical body, actual gzip chunk backing, local and HTTP range transport.
This is a reader-policy reference, not a native ZeroS3 representation or WAN benchmark."""
import zipfile,gzip,os,hashlib,random,sys,tempfile,time,collections,threading,http.server,http.client
from pathlib import Path
sources=[Path(s)for s in sys.argv[2:]]
out=Path(sys.argv[1]);rng=random.Random(5676)
def digest(b):return hashlib.sha256(b).digest()
def build_plain(source,p):
 spans=[];off=0
 with zipfile.ZipFile(source)as z,p.open('wb')as w:
  for f in z.infolist():
   if f.is_dir()or not f.file_size:continue
   n=0
   with z.open(f)as r:
    while(b:=r.read(1<<20)):w.write(b);n+=len(b)
   assert n==f.file_size;spans.append((off,n,f.compress_type));off+=n
 return spans,off
def build_backing(plain,encoded,block):
 index=[];pos=0
 with plain.open('rb')as f,encoded.open('wb')as w:
  while(b:=f.read(block)):
   z=gzip.compress(b,compresslevel=1,mtime=0);w.write(z);index.append((pos,len(z),len(b),digest(b)));pos+=len(z)
 return index,pos
class Handler(http.server.BaseHTTPRequestHandler):
 protocol_version='HTTP/1.1'
 def do_GET(self):
  q=self.headers.get('Range','');assert q.startswith('bytes=');a,b=map(int,q[6:].split('-'));assert 0<=a<=b<self.server.size
  data=os.pread(self.server.fd,b-a+1,a);assert len(data)==b-a+1
  self.send_response(206);self.send_header('Content-Length',str(len(data)));self.send_header('Content-Range',f'bytes {a}-{b}/{self.server.size}');self.end_headers();self.wfile.write(data)
 def log_message(self,*a):pass
class Transport:
 def __init__(self,fd,server,remote):
  self.fd=fd;self.conn=http.client.HTTPConnection('127.0.0.1',server.server_port,timeout=20)if remote else None
  self.calls=self.bytes=0
 def fetch(self,a,n):
  self.calls+=1;self.bytes+=n
  if self.conn is None:b=os.pread(self.fd,n,a)
  else:
   self.conn.request('GET','/body',headers={'Range':f'bytes={a}-{a+n-1}'})
   r=self.conn.getresponse();assert r.status==206;b=r.read()
  assert len(b)==n;return b
 def close(self):
  if self.conn:self.conn.close()
class Body:
 def __init__(self,tr,index,block,size):
  self.tr=tr;self.idx=index;self.block=block;self.size=size;self.cache=collections.OrderedDict();self.cap=16<<20;self.resident=0;self.clear()
 def clear(self):self.calls=self.logical=self.decoded=self.hits=0;self.tr.calls=self.tr.bytes=0
 def read(self,a,b):
  assert 0<=a<=b<=self.size
  self.calls+=1;self.logical+=b-a
  if a==b:return b''
  ids=range(a//self.block,(b-1)//self.block+1);need=[];got={}
  for i in ids:
   if i in self.cache:self.hits+=1;v=self.cache.pop(i);self.cache[i]=v;got[i]=v
   else:need.append(i)
  # The underlying backing has a known verified physical index. Adjacent
  # missing gzip extents are fetched as one exact range within this call.
  groups=[]
  for i in need:
   if groups and groups[-1][-1]+1==i:groups[-1].append(i)
   else:groups.append([i])
  for g in groups:
   start=self.idx[g[0]][0];last=self.idx[g[-1]];raw=self.tr.fetch(start,last[0]+last[1]-start)
   for i in g:
    p,n,size,h=self.idx[i];v=gzip.decompress(raw[p-start:p-start+n]);assert len(v)==size and digest(v)==h
    self.decoded+=size;got[i]=v
    if size<=self.cap:
     while self.resident+size>self.cap:
      _,drop=self.cache.popitem(last=False);self.resident-=len(drop)
     self.cache[i]=v;self.resident+=size
  ans=bytearray()
  for i in ids:
   v=got[i];lo=max(0,a-i*self.block);hi=min(len(v),b-i*self.block);ans+=v[lo:hi]
  assert len(ans)==b-a;return bytes(ans)
def plan(spans,mode,block):
 if mode=='direct':return [(a,b,[i])for i,(a,b)in enumerate(spans)]
 order=sorted(range(len(spans)),key=lambda i:spans[i]);groups=[]
 for i in order:
  a,b=spans[i]
  if groups:
   l,r,p=groups[-1];gap=0 if mode=='exact'else 65536 if mode=='gap64'else block
   admissible=a<=r+gap and max(b,r)-l<=1<<20
   if mode=='page':admissible=admissible and a//block<=(r-1)//block+1
   if admissible:groups[-1]=(l,max(r,b),p+[i]);continue
  groups.append((a,b,[i]))
 return groups
def replay(body,spans,oracle,mode):
 t=time.monotonic_ns();seen=[None]*len(spans);peak=0
 if mode=='window16':
  lo=0;buf=b''
  for i,(a,b)in enumerate(spans):
   if not(lo<=a and b<=lo+len(buf)):lo=a;buf=body.read(a,min(body.size,max(b,a+(16<<20))))
   peak=max(peak,len(buf));seen[i]=digest(buf[a-lo:b-lo])
 else:
  for a,b,ids in plan(spans,mode,body.block):
   v=body.read(a,b);peak=max(peak,len(v))
   for i in ids:
    x,y=spans[i];seen[i]=digest(v[x-a:y-a])
 assert seen==oracle
 return time.monotonic_ns()-t,peak
for source in sources:
 with tempfile.TemporaryDirectory(prefix='zip-body-',dir=out)as d:
  tmp=Path(d);plain=tmp/'plain';encoded=tmp/'encoded';members,size=build_plain(source,plain);fd0=os.open(plain,os.O_RDONLY)
  big=max(members,key=lambda x:x[1]);base=big[0]+max(0,big[1]//2-262144)
  profiles={
   'adjacent':[(a,a+n)for a,n,_ in members if n<=256<<10][:128],
   'cluster':[(min(base+i*4096,size-4096),min(base+i*4096,size-4096)+4096)for i in range(128)],
   'random':[(a,a+4096)for a in (rng.randrange(0,size-4096)for _ in range(128))],
   'repeat':[(base+(i%16)*2048,base+(i%16)*2048+4096)for i in range(128)],
  }
  oracles={k:[digest(os.pread(fd0,b-a,a))for a,b in v]for k,v in profiles.items()}
  print('source',source.name,'actualZipBytes',source.stat().st_size,'members',len(members),'plain',size,'maxMember',big[1],flush=True)
  for block in (65536,1<<20):
   idx,z=build_backing(plain,encoded,block);fd=os.open(encoded,os.O_RDONLY)
   server=http.server.ThreadingHTTPServer(('127.0.0.1',0),Handler);server.fd=fd;server.size=z
   th=threading.Thread(target=server.serve_forever,daemon=True);th.start()
   for remote in (False,True):
    for name,spans in profiles.items():
     if not spans:continue
     for mode in ('direct','exact','gap64','page','window16'):
      tr=Transport(fd,server,remote);body=Body(tr,idx,block,size)
      for stage in ('cold','warm'):
       body.clear();ns,peak=replay(body,spans,oracles[name],mode)
       print('arm',source.name,block,'http'if remote else 'file',name,mode,stage,'requests',len(spans),'bodyCalls',body.calls,'logicalB',body.logical,'fetches',tr.calls,'compressedB',tr.bytes,'decodedB',body.decoded,'cacheHits',body.hits,'peakWindowB',peak,'ns',ns,'exact',flush=True)
      tr.close()
   server.shutdown();server.server_close();th.join();os.close(fd)
  os.close(fd0)
print('all actual source ranges exact')
