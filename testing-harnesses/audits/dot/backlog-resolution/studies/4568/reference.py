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
 records=[]
 for x in external['entries']:
  ino=x['inode'];addr,raw,nr=natrec(ino);assert nr['ino']==ino and nr['nodeOffset']==0;mode=struct.unpack_from('<H',raw)[0];size=u64(raw,16);flags=raw[3];extra=struct.unpack_from('<H',raw,360)[0] if flags&32 else 0;assert size==x['bytes'] and mode&0xf000==0x8000 and extra%4==0;checksum=None
  if feature&0x20:
   assert extra>=12;want=u(raw,368);seed=crc(crc(crc(0xffffffff,sb[108:124]),raw[4076:4080]),raw[68:72]);assert crc(seed,raw[:368]+b'\0'*4+raw[372:])==want;checksum=want
  cap=923-extra//4-(50 if flags&1 else 0);nodes=[nr];runs=[];inline=bool(flags&2)
  if inline:
   off=360+extra+4;assert size<=(cap-1)*4;payload=raw[off:off+size];physical=addr*bs+off;dumpBaseSHA=sha(raw[364:364+size]);assert x['exact'] or dumpBaseSHA==x['sha'];runs=[dict(logical=0,offset=physical,bytes=size)] if size else []
  else:
   need=(size+bs-1)//bs;ptr=list(struct.unpack_from('<'+'I'*min(cap,need),raw,360+extra))
   for j in range(2):
    if len(ptr)>=need:break
    nid=u(raw,4052+4*j);assert nid!=0;na,dn,ni=natrec(nid);assert ni['ino']==ino and ni['nodeOffset']==j+1;nodes.append(ni);k=min(1018,need-len(ptr));ptr.extend(struct.unpack_from('<'+'I'*k,dn))
   assert len(ptr)==need;payload=bytearray();physical=None
   for i,a in enumerate(ptr):
    n=min(bs,size-i*bs);assert a==0 or main<=a<len(b)//bs;v=block(a)[:n] if a else b'\0'*n;payload+=v;off=a*bs if a else None
    if runs and off is not None and runs[-1]['offset'] is not None and off==runs[-1]['offset']+runs[-1]['bytes']:runs[-1]['bytes']+=n
    elif runs and off is None and runs[-1]['offset'] is None:runs[-1]['bytes']+=n
    else:runs.append(dict(logical=i*bs,offset=off,bytes=n))
   dumpBaseSHA=None
  expected=next(a for a in q['entries'] if a['path']==x['path']);assert sha(payload)==expected['sha'];records.append(dict(inode=ino,path=x['path'],size=size,sha=sha(payload),externalDumpSHA=x['sha'],externalExact=x['exact'],inline=inline,extra=extra,inlineOffset=physical,inlineBaseSHA=dumpBaseSHA,inodeChecksum=checksum,links=u(raw,12),nodes=nodes,runs=runs))
 rows.append(dict(feature=q['feature'],file=q['file'],fileSHA=q['fileSHA'],checkpoints=cps,chosen=chosen,natJournal=0,records=records))
print(json.dumps(dict(rows=rows,files=len(rows),records=sum(len(r['records']) for r in rows),logicalBytes=sum(x['size'] for r in rows for x in r['records']),externalDisagreements=sum(not x['externalExact'] for r in rows for x in r['records'])),separators=(',',':')))
