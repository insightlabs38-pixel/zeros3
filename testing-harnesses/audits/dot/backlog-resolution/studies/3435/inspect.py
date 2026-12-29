import os,struct,hashlib,json,sys,pathlib
import pyfsfat
p=pathlib.Path(sys.argv[1]);f=p.open('rb');rd=lambda off,n:(f.seek(off),f.read(n))[1]
u16=lambda b,i:struct.unpack_from('<H',b,i)[0]
u32=lambda b,i:struct.unpack_from('<I',b,i)[0]
u64=lambda b,i:struct.unpack_from('<Q',b,i)[0]
def rotate_sum(data,width,skip=()):
 x=0;mask=(1<<width)-1
 for i,b in enumerate(data):
  if i in skip:continue
  x=((x>>1)|((x&1)<<(width-1)))+b;x&=mask
 return x
b=rd(0,512);assert b[3:11]==b'EXFAT   ';sector=1<<b[108];cl=sector*(1<<b[109]);fat=u32(b,80)*sector;heap=u32(b,88)*sector;count=u32(b,92);root=u32(b,96);assert b[110]==1
for off in (0,12*sector):
 boot=rd(off,11*sector);s=rotate_sum(boot,32,(106,107,112));assert rd(off+11*sector,sector)==struct.pack('<I',s)*(sector//4)
def cluster(n):assert 2<=n<count+2;return heap+(n-2)*cl
def chain(n):
 out=[];seen=set()
 while n<0xfffffff8:
  assert n not in seen;seen.add(n);cluster(n);out.append(n);n=u32(rd(fat+n*4,4),0)
 return out
def readclusters(c):return b''.join(rd(cluster(i),cl)for i in c)
rs=readclusters(chain(root));meta={}
for i in range(0,len(rs),32):
 e=rs[i:i+32];t=e[0]
 if not t:break
 if t in (0x81,0x82):assert t not in meta;meta[t]=e
bm=meta[0x81];up=meta[0x82];bitmap=readclusters(chain(u32(bm,20)))[:u64(bm,24)]
raw=readclusters(chain(u32(up,20)))[:u64(up,24)];assert rotate_sum(raw,32)==u32(up,4)
words=list(struct.unpack('<'+'H'*(len(raw)//2),raw));table=[];j=0
while j<len(words):
 w=words[j];j+=1
 if w==0xffff and len(table)<65535:
  n=words[j];j+=1;assert n and len(table)+n<=65536;table.extend(range(len(table),len(table)+n))
 else:table.append(w)
assert len(table)==65536
used=set()
def own(c):
 for n in c:
  assert bitmap[(n-2)//8]&(1<<((n-2)%8));assert n not in used;used.add(n)
own(chain(root));own(chain(u32(bm,20)));own(chain(u32(up,20)))
v=pyfsfat.volume();v.open(str(p));rows=[]
def walk(c,external,parent=''):
 data=readclusters(c);i=0;ext={x.name:x for x in external.sub_file_entries};found=set()
 while i+32<=len(data):
  a=data[i:i+32];t=a[0]
  if not t:break
  if t!=0x85:i+=32;continue
  n=a[1];group=data[i:i+(n+1)*32];i+=len(group);assert len(group)==(n+1)*32 and n>=2
  assert rotate_sum(group,16,(2,3))==u16(a,2)
  stream=group[32:64];assert stream[0]==0xc0
  ln=stream[3];names=b''.join(group[k+2:k+32]for k in range(64,len(group),32)if group[k]==0xc1);assert len(names)>=ln*2
  words=list(struct.unpack('<'+'H'*ln,names[:ln*2]));name=names[:ln*2].decode('utf-16le')
  assert rotate_sum(b''.join(struct.pack('<H',table[z])for z in words),16)==u16(stream,4)
  first=u32(stream,20);size=u64(stream,24);valid=u64(stream,8);assert valid<=size;flags=stream[1];nc=(size+cl-1)//cl
  cs=list(range(first,first+nc))if flags&2 else chain(first)if first else [];assert len(cs)==nc;own(cs)
  attr=u16(a,4);x=ext[name];found.add(name);assert x.file_attribute_flags==attr and x.size==size
  path=parent+'/'+name;rec=dict(path=path,attr=attr,size=size,valid=valid,flags=flags,first=first,clusters=len(cs),runs=sum(j==0 or cs[j]!=cs[j-1]+1 for j in range(len(cs))),entry_checksum=u16(a,2),name_hash=u16(stream,4))
  if attr&16:walk(cs,x,path)
  elif not parent.startswith(('/audio','/movie')):
   got=readclusters(cs)[:valid]+bytes(size-valid);h=hashlib.sha256(got).hexdigest();assert h==hashlib.sha256(x.read_buffer_at_offset(size,0)).hexdigest();rec['sha']=h
  rows.append(rec)
 assert found==set(ext)
walk(chain(root),v.root_directory);v.close()
print(json.dumps(dict(file=p.name,image_sha=hashlib.sha256(p.read_bytes()).hexdigest(),sector=sector,cluster=cl,clusters=count,root=root,bitmap_bytes=len(bitmap),upcase_bytes=len(raw),upcase_checksum=u32(up,4),used_clusters=len(used),records=sorted(rows,key=lambda r:r['path']),oracle=pyfsfat.get_version()),indent=2,ensure_ascii=False))
