"""Metadata-only controlled FAT32 data-volume producer.
The existing file bodies are not copied here; file records identify immutable source SHA and byte placement.
A separate native volume test maps verified original object chunks and independently populates/extracts the image.
"""
from pathlib import Path
import hashlib,json,struct,sys,collections
B=4096; SECTOR=512; TOTAL=300<<20; RESERVED=32; SPF=8
def p16(a,o,v):struct.pack_into('<H',a,o,v)
def p32(a,o,v):struct.pack_into('<I',a,o,v)
def sha_file(p):
 h=hashlib.sha256()
 with p.open('rb') as f:
  for b in iter(lambda:f.read(1<<20),b''):h.update(b)
 return h.hexdigest()
class Node:
 def __init__(self,name,path,parent=None,src=None,size=0,sha=None):
  self.name=name;self.path=path;self.parent=parent;self.src=src;self.size=size;self.sha=sha;self.children={};self.cluster=0;self.count=0
 @property
 def isdir(self):return self.src is None and self.sha is None
def units(name):
 b=name.encode('utf-16le');return list(struct.unpack('<'+'H'*(len(b)//2),b))
def lfn_count(name):return (len(units(name))+12)//13
def lfn(name,short):
 u=units(name);assert 0<len(u)<=255
 chk=0
 for c in short:chk=((chk&1)<<7)+(chk>>1)+c;chk&=255
 if len(u)%13:u+=[0]+[0xffff]*((12-len(u)%13)%13)
 assert len(u)%13==0
 out=[]
 for j in range(len(u)//13,0,-1):
  a=bytearray(32);a[0]=j|(0x40 if j==len(u)//13 else 0);a[11]=0x0f;a[12]=0;a[13]=chk
  for o,v in zip([1,3,5,7,9,14,16,18,20,22,24,28,30],u[(j-1)*13:j*13]):p16(a,o,v)
  out.append(a)
 return b''.join(out)
def shortent(name,attr,cluster,size):
 assert len(name)==11
 a=bytearray(32);a[:11]=name;a[11]=attr;date=(2026-1980)<<9|1<<5|1
 for o in (16,18,24):p16(a,o,date)
 p16(a,20,cluster>>16);p16(a,26,cluster&0xffff);p32(a,28,size)
 return a
def add(root,path,src,size,sha):
 at=root
 parts=path.split('/')
 for j,name in enumerate(parts):
  assert name and name not in ('.','..') and not any(ch in name for ch in '\\:*?"<>|') and not name.endswith((' ','.')) and len(units(name))<=255
  key=name.casefold()
  if j==len(parts)-1:
   assert key not in at.children,('name collision',path)
   at.children[key]=Node(name,path,at,src,size,sha)
  else:
   if key not in at.children:at.children[key]=Node(name,'/'.join(parts[:j+1]),at)
   at=at.children[key];assert at.isdir and at.name==name
def walk(n):
 yield n
 for _,c in sorted(n.children.items()):yield from walk(c)
def make(tree,manifest,out):
 out.mkdir(parents=True,exist_ok=True)
 root=Node('','')
 files=[]
 for line in manifest.read_text().splitlines():
  sz,sha,path=line.split('\t',2);sz=int(sz);src=tree/path
  assert src.is_file() and src.stat().st_size==sz and sha_file(src)==sha
  add(root,path,path,sz,sha);files.append((path,sz,sha))
 # Real source aliases under names that require long names and UTF-16, plus an empty file.
 chosen=next((p,n,h) for p,n,h in files if 4096<n<1<<20)
 for alt in ['FAT Reference/Long Filename With Spaces.bin','FAT Reference/Research αβγ.json']:
  add(root,alt,*chosen)
 add(root,'FAT Reference/Empty file.txt','',0,hashlib.sha256(b'').hexdigest())
 nodes=list(walk(root));allfiles=[n for n in nodes if not n.isdir]
 fsz=8
 while True:
  clusters=(TOTAL//SECTOR-RESERVED-2*fsz)//SPF
  need=((clusters+2)*4+SECTOR-1)//SECTOR;need=(need+7)//8*8
  if need<=fsz:break
  fsz=need
 assert 65525<=clusters<0x0ffffff5
 data_sector=RESERVED+2*fsz;assert data_sector%SPF==0
 fat=bytearray(fsz*SECTOR);p32(fat,0,0x0ffffff8);p32(fat,4,0xffffffff)
 nextcluster=2
 for n in nodes:
  if n.isdir:
   records=(1 if n.parent is None else 2)+1+sum(lfn_count(c.name)+1 for c in n.children.values())
   n.count=(records*32+B-1)//B
  else:n.count=(n.size+B-1)//B
  if n.count:
   n.cluster=nextcluster;nextcluster+=n.count;assert nextcluster<=clusters+2
   for k in range(n.count):p32(fat,(n.cluster+k)*4,n.cluster+k+1 if k+1<n.count else 0x0fffffff)
 def off(cluster):assert cluster>=2;return (data_sector+(cluster-2)*SPF)*SECTOR
 assert root.cluster==2
 reserved=bytearray(RESERVED*SECTOR);boot=bytearray(SECTOR)
 boot[:3]=b'\xeb\x58\x90';boot[3:11]=b'ZEROS3  ';p16(boot,11,SECTOR);boot[13]=SPF;p16(boot,14,RESERVED);boot[16]=2;boot[21]=0xf8;p16(boot,24,63);p16(boot,26,255);p32(boot,32,TOTAL//SECTOR);p32(boot,36,fsz);p32(boot,44,root.cluster);p16(boot,48,1);p16(boot,50,6)
 boot[64]=0x80;boot[66]=0x29;p32(boot,67,0x7212026);label=b'ZEROS3 DATA';boot[71:82]=label;boot[82:90]=b'FAT32   ';boot[510:512]=b'\x55\xaa'
 info=bytearray(SECTOR);p32(info,0,0x41615252);p32(info,484,0x61417272);p32(info,488,clusters-(nextcluster-2));p32(info,492,nextcluster if nextcluster<clusters+2 else 0xffffffff);p32(info,508,0xaa550000)
 tail=bytearray(SECTOR);tail[510:512]=b'\x55\xaa'
 for a,x in [(0,boot),(1,info),(2,tail),(6,boot),(7,info),(8,tail)]:reserved[a*SECTOR:(a+1)*SECTOR]=x
 payload={}
 def addmeta(at,body):
  assert at%B==0 and len(body)%B==0
  for j in range(0,len(body),B):
   assert at+j not in payload
   x=body[j:j+B]
   if any(x):payload[at+j]=bytes(x)
 addmeta(0,reserved)
 addmeta(RESERVED*SECTOR,fat);addmeta((RESERVED+fsz)*SECTOR,fat)
 for n in nodes:
  if not n.isdir:continue
  data=bytearray()
  if n.parent is None:data+=shortent(label,8,0,0)
  else:
   data+=shortent(b'.          ',16,n.cluster,0);data+=shortent(b'..         ',16,0 if n.parent.parent is None else n.parent.cluster,0)
  for j,(_,c) in enumerate(sorted(n.children.items()),1):
   short=(f'F{j:07X}'+('DIR' if c.isdir else 'DAT')).encode('ascii')
   data+=lfn(c.name,short);data+=shortent(short,16 if c.isdir else 32,c.cluster,0 if c.isdir else c.size)
  data+=bytes(n.count*B-len(data))
  addmeta(off(n.cluster),data)
 fields={'size':TOTAL,'cluster_bytes':B,'data_start':data_sector*SECTOR,'clusters':clusters,'allocated_clusters':nextcluster-2,'fat_sectors':fsz,'metadata':[],'files':[],'directories':[n.path for n in nodes if n.isdir and n.parent is not None]}
 with (out/'metadata.bin').open('wb') as f:
  for a,b in sorted(payload.items()):
   fields['metadata'].append({'off':a,'source_off':f.tell(),'n':len(b),'sha256':hashlib.sha256(b).hexdigest()});f.write(b)
 for n in allfiles:
  fields['files'].append({'path':n.path,'source':n.src,'size':n.size,'sha256':n.sha,'off':off(n.cluster) if n.count else 0})
 (out/'plan.json').write_text(json.dumps(fields,ensure_ascii=False,sort_keys=True,separators=(',',':'))+'\n')
 print(out.name,len(allfiles),len(fields['directories']),sum(n.size for n in allfiles),len(payload)*B,fields['allocated_clusters'],fields['clusters'])
if __name__=='__main__':make(Path(sys.argv[1]),Path(sys.argv[2]),Path(sys.argv[3]))
