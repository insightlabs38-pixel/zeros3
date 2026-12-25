"""Independent PyFatFS reader plus direct FAT structural consistency checks."""
import hashlib,json,struct,sys
from pathlib import Path
from pyfatfs.PyFatFS import PyFatFS
image,plan=Path(sys.argv[1]),json.loads(Path(sys.argv[2]).read_text())
def u16(b,o):return struct.unpack_from('<H',b,o)[0]
def u32(b,o):return struct.unpack_from('<I',b,o)[0]
with image.open('rb') as f:
 def read(a,n):f.seek(a);b=f.read(n);assert len(b)==n;return b
 boot=read(0,512);assert boot[510:]==b'\x55\xaa'
 bs=u16(boot,11);spc=boot[13];res=u16(boot,14);nf=boot[16];total=u32(boot,32);sizefat=u32(boot,36);rc=u32(boot,44)
 assert bs==512 and nf==2 and image.stat().st_size==bs*total==plan['size'] and read(u16(boot,50)*bs,512)==boot
 data=(res+nf*sizefat)*bs;cb=bs*spc;clusters=(total-res-nf*sizefat)//spc
 assert data==plan['data_start'] and cb==plan['cluster_bytes'] and clusters>=65525
 fat=read(res*bs,sizefat*bs);assert fat==read((res+sizefat)*bs,sizefat*bs)
 def entry(c):return u32(fat,4*c)&0x0fffffff
 allocated={c for c in range(2,clusters+2) if entry(c)!=0}
 info=read(u16(boot,48)*bs,bs);assert u32(info,0)==0x41615252 and u32(info,484)==0x61417272 and u32(info,488)==clusters-len(allocated) and u32(info,508)==0xaa550000
 assert read((u16(boot,50)+1)*bs,bs)==info
 used=set();files=dirs=0
 def chain(c):
  out=[]
  while True:
   assert 2<=c<clusters+2 and c not in used
   used.add(c);out.append(c);n=entry(c)
   if n>=0x0ffffff8:return out
   assert n not in (0,1,0x0ffffff7);c=n
 def walk(c,parent=None):
  global files,dirs
  clusters0=chain(c);buf=b''.join(read(data+(i-2)*cb,cb) for i in clusters0)
  dot=0
  for at in range(0,len(buf),32):
   a=buf[at:at+32]
   if a[0]==0:break
   if a[0]==0xe5 or a[11]==0x0f or a[11]&8:continue
   n=(u16(a,20)<<16)|u16(a,26);size=u32(a,28)
   if a[:11] in (b'.          ',b'..         '):
    assert parent is not None and size==0 and n==(c if a[1]==32 else (0 if parent==rc else parent));dot+=1;continue
   if a[11]&16:
    assert size==0;dirs+=1;walk(n,c)
   else:
    files+=1
    if size:assert len(chain(n))==(size+cb-1)//cb
    else:assert n==0
  if parent is not None:assert dot==2
 walk(rc);assert allocated==used and len(allocated)==plan['allocated_clusters']
 assert files==len(plan['files']) and dirs==len(plan['directories'])
with PyFatFS(str(image),read_only=True,utc=True,lazy_load=True) as fs:
 expected={x['path']:x for x in plan['files']}
 found={x.lstrip('/') for x in fs.walk.files('/')};assert found==set(expected),(found-set(expected),set(expected)-found)
 dirs={x.lstrip('/') for x in fs.walk.dirs('/')};assert dirs==set(plan['directories']),(dirs-set(plan['directories']),set(plan['directories'])-dirs)
 for name,p in expected.items():
  h=hashlib.sha256();count=0
  with fs.openbin('/'+name,'r') as f:
   for b in iter(lambda:f.read(1<<20),b''):h.update(b);count+=len(b)
  assert count==p['size'] and h.hexdigest()==p['sha256'],name
 print('independent PyFatFS + mirrored FAT, allocated chain, directory/file path and full SHA checks PASS',files,len(dirs),len(used))
