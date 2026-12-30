"""Independent F2FS original checkpoint/NAT/inode and direct-node payload proof."""
import pathlib,sys,json,hashlib,struct,zlib
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest();crc=lambda seed,z:zlib.crc32(z,seed^0xffffffff)^0xffffffff
ext=json.load(open('studies/4567/out/result.json'))['rows'];rows=[]
for q,external in zip(json.load(open('studies/4566/out/result.json'))['rows'],ext):
 b=(root/q['file']).read_bytes();assert sha(b)==q['fileSHA'];bs=4096;sb=b[1024:4096];assert sb==b[5120:8192];u=lambda z,p:struct.unpack_from('<I',z,p)[0];u64=lambda z,p:struct.unpack_from('<Q',z,p)[0];magic=u(sb,0);assert magic==0xf2f52010 and u(sb,16)==12 and u(sb,20)==9 and u64(sb,36)==len(b)//bs;cp,sit,nat,ssa,main=struct.unpack_from('<IIIII',sb,76);payload=u(sb,1664);feature=u(sb,2180);assert payload==0 and feature in (0,0x28)
 def block(i):assert 0<=i<len(b)//bs;return b[i*bs:(i+1)*bs]
 cps=[]
 for at in (cp,cp+512):
  z=block(at);version=u64(z,0);flags,n,start,nn,ni,nextnid,sitb,natb,off=struct.unpack_from('<9I',z,132);assert 2<=n<=512 and 0<off<=4092 and crc(magic,z[:off])==u(z,off);last=block(at+n-1);assert last==z;cps.append(dict(block=at,version=version,flags=flags,blocks=n,startSum=start,natBitmapBytes=natb,sitBitmapBytes=sitb,sha=sha(z)))
 # Both actual packs have exact tied version, first noncompact checkpoint selected by official dump.
 chosen=max(cps,key=lambda x:x['version']);assert not chosen['flags']&4
 z=block(chosen['block']);bitmap=z[192+chosen['sitBitmapBytes']:192+chosen['sitBitmapBytes']+chosen['natBitmapBytes']];hot=block(chosen['block']+chosen['startSum']);assert struct.unpack_from('<H',hot,3584)[0]==0
 def natrec(i):
  index=i//455;seg=index//512;copy=bool(bitmap[index//8]&(128>>(index%8)));at=nat+seg*1024+index%512+(512 if copy else 0);entry=block(at);ver,ino,addr=struct.unpack_from('<BII',entry,9*(i%455));assert main<=addr<len(b)//bs;raw=block(addr);nid,owner,flag,cpver,nextblk=struct.unpack_from('<IIIQI',raw,4072);assert nid==i and owner==ino;return addr,raw,dict(nid=i,ino=ino,version=ver,natBlock=at,nodeBlock=addr,sha=sha(raw),nodeOffset=flag>>3,checkpointVersion=cpver)

 directories=[];entries=[];visited=set()
 def walk(ino,path,parent):
  assert ino not in visited;visited.add(ino);addr,z,record=natrec(ino);mode=struct.unpack_from('<H',z)[0];size=u64(z,16);flags=z[3];extra=struct.unpack_from('<H',z,360)[0] if flags&32 else 0;assert mode&0xf000==0x4000 and not flags&4 and size%bs==0
  cap=923-extra//4-(50 if flags&1 else 0);assert size//bs<=cap;ptrs=struct.unpack_from('<'+'I'*(size//bs),z,360+extra);dirs=[];dots=[];blocks=[]
  for i,p in enumerate(ptrs):
   if p==0:continue
   assert main<=p<len(b)//bs;raw=block(p);blocks.append(dict(logical=i,block=p,sha=sha(raw)));slot=0
   while slot<214:
    if not raw[slot//8]&(1<<(slot%8)):slot+=1;continue
    h,child,n,typ=struct.unpack_from('<IIHB',raw,30+11*slot);slots=(n+7)//8;assert 0<n<=255 and slot+slots<=214 and all(raw[j//8]&(1<<(j%8)) for j in range(slot,slot+slots));name=raw[2384+8*slot:2384+8*slot+n].decode();slot+=slots
    if name in ('.','..'):dots.append((name,child));continue
    ca,c,node=natrec(child);cmode=struct.unpack_from('<H',c)[0];isdir=cmode&0xf000==0x4000;link=cmode&0xf000==0xa000;assert typ==(2 if isdir else 7 if link else 1);size=u64(c,16);row=dict(path=path.rstrip('/')+'/'+name,inode=child,parent=ino,mode=cmode,links=u(c,12),size=size,node=node,directory=isdir,symlink=link,hash=h)
    if link:
     flags=c[3];extra=struct.unpack_from('<H',c,360)[0] if flags&32 else 0;assert flags&2;data=c[364+extra:364+extra+size];row['targetSHA']=sha(data)
    entries.append(row)
    if isdir:dirs.append((child,row['path']))
  assert sorted(dots)==[('.',ino),('..',parent)];directories.append(dict(path=path,inode=ino,parent=parent,node=record,blocks=blocks))
  for child,p in dirs:walk(child,p,ino)
 walk(3,'/',3)
 assert {x['path'] for x in entries}=={'/alias','/empty','/large','/link','/nested','/nested/text-天气','/sparse','/tiny'}
 assert next(x for x in entries if x['path']=='/alias')['inode']==next(x for x in entries if x['path']=='/tiny')['inode']==4
 expected={x['path']:x['inode'] for x in entries};sourceTree=q['tree'];assert all(f'<ino = 0x{n:x}>' in sourceTree for n in expected.values())
 rows.append(dict(feature=q['feature'],file=q['file'],fileSHA=q['fileSHA'],dirs=directories,entries=entries))
print(json.dumps(dict(rows=rows,files=len(rows),directories=sum(len(r['dirs']) for r in rows),entries=sum(len(r['entries']) for r in rows)),separators=(',',':')))
