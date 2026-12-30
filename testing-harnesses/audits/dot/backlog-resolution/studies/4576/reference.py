"""Independent source proof and external readback for the actual ordinary indirect file."""
import pathlib,sys,json,hashlib,struct,zlib,subprocess,os,tempfile,gzip
root=pathlib.Path(sys.argv[1]).absolute();tools=pathlib.Path(sys.argv[2]).absolute()/'root/usr/sbin';q=json.load(open('studies/4575/out/result.json'));sha=lambda b:hashlib.sha256(b).hexdigest();crc=lambda seed,z:zlib.crc32(z,seed^0xffffffff)^0xffffffff
compressed=b''.join(p.read_bytes() for p in sorted(pathlib.Path('studies/4575/fixtures').glob('*.part-*')));assert sha(compressed)==q['gzipSHA'];b=gzip.decompress(compressed);assert sha(b)==q['fileSHA'];image=root/q['file'];assert sha(image.read_bytes())==q['fileSHA']
with tempfile.TemporaryDirectory(dir=str(root)) as w:
 p=subprocess.run([str(tools/'dump.f2fs'),'-i','0x4',str(image)],cwd=w,env=dict(os.environ,LC_ALL='C.UTF-8'),input=b'y\n',stdout=subprocess.PIPE,stderr=subprocess.STDOUT,check=True);files=[x for x in (pathlib.Path(w)/'lost_found').rglob('*') if x.is_file() and not x.is_symlink()];assert len(files)==1;external=files[0].read_bytes();assert sha(external)==q['payloadSHA'] and len(external)==q['payloadBytes']
bs=4096;sb=b[1024:4096];assert sb==b[5120:8192];u=lambda z,p:struct.unpack_from('<I',z,p)[0];u64=lambda z,p:struct.unpack_from('<Q',z,p)[0];magic=u(sb,0);assert magic==0xf2f52010 and u(sb,16)==12 and u(sb,20)==9 and u64(sb,36)==len(b)//bs;cp,sit,nat,ssa,main=struct.unpack_from('<IIIII',sb,76);assert u(sb,1664)==0 and u(sb,2180)==0x28
def block(i):assert 0<=i<len(b)//bs;return b[i*bs:(i+1)*bs]
cps=[]
for at in (cp,cp+512):
 z=block(at);version=u64(z,0);flags,n,start,nn,ni,nextnid,sitb,natb,off=struct.unpack_from('<9I',z,132);assert 2<=n<=512 and 0<off<=4092 and crc(magic,z[:off])==u(z,off) and block(at+n-1)==z;cps.append(dict(block=at,version=version,flags=flags,blocks=n,startSum=start,natBitmapBytes=natb,sitBitmapBytes=sitb,sha=sha(z)))
chosen=max(cps,key=lambda x:x['version']);assert not chosen['flags']&4
z=block(chosen['block']);bitmap=z[192+chosen['sitBitmapBytes']:192+chosen['sitBitmapBytes']+chosen['natBitmapBytes']];hot=block(chosen['block']+chosen['startSum']);assert struct.unpack_from('<H',hot,3584)[0]==0
def natrec(i,offset):
 index=i//455;seg=index//512;copy=bool(bitmap[index//8]&(128>>(index%8)));at=nat+seg*1024+index%512+(512 if copy else 0);entry=block(at);ver,ino,addr=struct.unpack_from('<BII',entry,9*(i%455));assert main<=addr<len(b)//bs;raw=block(addr);nid,owner,flag,cpver,nextblk=struct.unpack_from('<IIIQI',raw,4072);assert nid==i and owner==ino==4 and flag>>3==offset;return raw,dict(nid=i,ino=ino,version=ver,natBlock=at,nodeBlock=addr,sha=sha(raw),nodeOffset=flag>>3,checkpointVersion=cpver)
raw,nr=natrec(4,0);size=u64(raw,16);flags=raw[3];extra=struct.unpack_from('<H',raw,360)[0];assert size==q['payloadBytes'] and flags&32 and not flags&2
seed=crc(crc(crc(0xffffffff,sb[108:124]),raw[4076:4080]),raw[68:72]);assert crc(seed,raw[:368]+b'\0'*4+raw[372:])==u(raw,368)
cap=923-extra//4-(50 if flags&1 else 0);need=(size+bs-1)//bs;ptr=list(struct.unpack_from('<'+'I'*min(cap,need),raw,360+extra));nodes=[nr]
def direct(nid,offset):
 z,r=natrec(nid,offset);nodes.append(r);k=min(1018,need-len(ptr));ptr.extend(struct.unpack_from('<'+'I'*k,z))
for j in range(2):
 direct(u(raw,4052+4*j),j+1)
for j in range(2):
 if len(ptr)>=need:break
 offset=3+j*1019;z,r=natrec(u(raw,4060+4*j),offset);nodes.append(r)
 for i in range(1018):
  if len(ptr)>=need:break
  direct(u(z,4*i),offset+1+i)
assert len(ptr)==need
payload=bytearray();runs=[]
for i,a in enumerate(ptr):
 n=min(bs,size-i*bs);assert a==0 or main<=a<len(b)//bs;v=block(a)[:n] if a else b'\0'*n;payload+=v;off=a*bs if a else None
 if runs and off is not None and runs[-1]['offset'] is not None and off==runs[-1]['offset']+runs[-1]['bytes']:runs[-1]['bytes']+=n
 elif runs and off is None and runs[-1]['offset'] is None:runs[-1]['bytes']+=n
 else:runs.append(dict(logical=i*bs,offset=off,bytes=n))
assert payload==external
print(json.dumps(dict(fileSHA=q['fileSHA'],sha=sha(payload),bytes=size,extra=extra,inlineCapacity=cap,nodes=nodes,runs=runs,externalSHA=sha(external),dataBlocks=len(ptr),checkpoints=cps),separators=(',',':')))
