"""Healthy deterministic tar header-only layout, data starts at 4KiB.
PAX comment records are padding metadata, never extra visible files.
File bodies are represented by immutable source SHA and offset; actual bytes
are mapped later from native verified object chunks.
"""
from pathlib import Path
import tarfile,hashlib,json,sys
B=4096
class Layout:
 def __init__(self):self.at=0;self.meta={};self.files=[];self.dirs=[];self.pax=0
 def put(self,b):
  while b:
   block=self.at//B*B;off=self.at-block;n=min(B-off,len(b));x=self.meta.setdefault(block,bytearray(B));x[off:off+n]=b[:n];b=b[n:];self.at+=n
 def skip(self,n):assert n>=0;self.at+=n
 def pad(self,n):self.skip((-self.at)%n)
 def header(self,name,kind,size=0):
  h=tarfile.TarInfo(name);h.type=kind;h.size=size;h.mode=0o755 if kind==tarfile.DIRTYPE else 0o644;h.uid=h.gid=0;h.mtime=1767225600
  b=h.tobuf(format=tarfile.USTAR_FORMAT,encoding='utf-8',errors='strict');assert len(b)==512
  self.put(b)
 def directory(self,name):
  self.header(name+'/',tarfile.DIRTYPE);self.dirs.append(name)
 def regular(self,name,src,size,sha):
  delta=(-(self.at+512))%B
  if delta:
   if delta<1024:delta+=B
   plen=delta-512
   pref=f'{plen} comment='.encode();body=pref+b'x'*(plen-len(pref)-1)+b'\n'
   assert len(body)==plen
   self.header(f'PaxHeaders/Align{self.pax:07d}',tarfile.XHDTYPE,plen);self.put(body);self.pax+=1
  self.header(name,tarfile.REGTYPE,size);assert self.at%B==0
  self.files.append(dict(path=name,source=src,size=size,sha256=sha,off=self.at))
  self.skip(size);self.pad(512)
 def finish(self,out):
  self.skip(1024);self.pad(B);out.mkdir(parents=True,exist_ok=True)
  plan=dict(size=self.at,metadata=[],files=self.files,directories=self.dirs,pax_entries=self.pax)
  with (out/'metadata.bin').open('wb') as f:
   for off,b in sorted(self.meta.items()):
    if not any(b):continue
    plan['metadata'].append(dict(off=off,source_off=f.tell(),n=len(b),sha256=hashlib.sha256(b).hexdigest()));f.write(b)
  (out/'plan.json').write_text(json.dumps(plan,ensure_ascii=False,separators=(',',':'))+'\n')
  # Only sparse metadata bytes, no file source body. mkfs tar-index must not
  # depend on missing body data; actual native tar later independently checked.
  with (out/'headers.tar').open('wb') as f:
   f.truncate(self.at)
   for off,b in self.meta.items():f.seek(off);f.write(b)
  with tarfile.open(out/'headers.tar','r:') as t:
   names={x.name for x in t.getmembers() if x.isfile()};assert names=={x['path'] for x in self.files},(names^set(x['path'] for x in self.files))
   for x in t.getmembers():
    if x.isfile():assert x.offset_data%4096==0,(x.name,x.offset_data)
  print(out.name,self.at,len(self.files),len(self.dirs),len(plan['metadata'])*B,self.pax)
def make(tree,manifest,out):
 rows=[]
 for line in manifest.read_text().splitlines():
  sz,sha,path=line.split('\t',2);sz=int(sz)
  p=tree/path;assert p.is_file() and p.stat().st_size==sz
  h=hashlib.sha256()
  with p.open('rb') as f:
   for b in iter(lambda:f.read(1<<20),b''):h.update(b)
  assert h.hexdigest()==sha
  rows.append((path,path,sz,sha))
 chosen=next((s,n,h) for _,s,n,h in rows if 4096<n<1<<20)
 for n in ('EROFS Reference/Long Filename With Spaces.bin','EROFS Reference/Research αβγ.json'):rows.append((n,*chosen))
 rows.append(('EROFS Reference/Empty file.txt','',0,hashlib.sha256(b'').hexdigest()))
 dirs=set()
 for path,_,_,_ in rows:
  parts=path.split('/')
  for j in range(1,len(parts)):dirs.add('/'.join(parts[:j]))
 lay=Layout()
 for x in sorted(dirs,key=lambda k:(k.count('/'),k)):lay.directory(x)
 for row in sorted(rows):lay.regular(*row)
 lay.finish(out)
if __name__=='__main__':make(*(Path(x) for x in sys.argv[1:4]))
