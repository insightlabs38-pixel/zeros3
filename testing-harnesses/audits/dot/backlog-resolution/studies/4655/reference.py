"""Independent original concatenated send stream proof against official segmented dumps."""
import pathlib,sys,json,struct,hashlib,subprocess,tempfile,os,collections,uuid
z=pathlib.Path(sys.argv[1]).read_bytes();tool=pathlib.Path(sys.argv[2]).absolute()/'root';sha=lambda b:hashlib.sha256(b).hexdigest();assert sha(z)=='bb6b5182430de101adbc3f77035f13b15ab180ee3f3028b95f2ea50888ce0827'
env=dict(os.environ,LD_LIBRARY_PATH=str(tool/'usr/lib/x86_64-linux-gnu'),LC_ALL='C.UTF-8',TZ='UTC')
table=[]
for i in range(256):
 c=i
 for _ in range(8):c=(c>>1)^((-(c&1))&0x82f63b78)
 table.append(c)
def crc(raw):
 c=0
 for b in raw:c=table[(c^b)&255]^(c>>8)
 return c
names={1:'subvol',2:'snapshot',3:'mkfile',4:'mkdir',5:'mknod',6:'mkfifo',7:'mksock',8:'symlink',9:'rename',10:'link',11:'unlink',12:'rmdir',13:'set_xattr',14:'remove_xattr',15:'write',16:'clone',17:'truncate',18:'chmod',19:'chown',20:'utimes',21:'end',22:'update_extent'}
streams=[];at=0
while at<len(z):
 start=at;assert z[at:at+13]==b'btrfs-stream\0';version=struct.unpack_from('<I',z,at+13)[0];assert version==1;at+=17;cmds=[];clones=[]
 while True:
  off=at;n,c,expected=struct.unpack_from('<IHI',z,at);end=at+10+n;assert end<=len(z) and c in names;assert crc(z[at:at+6]+bytes(4)+z[at+10:end])==expected
  attrs=[];seen={};a=at+10
  while a<end:
   t,size=struct.unpack_from('<HH',z,a);a+=4;assert 0<t<=24 and a+size<=end and t not in seen;raw=z[a:a+size];seen[t]=raw
   rec=dict(type=t,offset=a,bytes=size,sha=sha(raw))
   if t in (1,20):assert size==16;rec['uuid']=str(uuid.UUID(bytes=raw))
   elif t in (2,3,4,5,6,7,8,18,21,23,24):assert size==8;rec['value']=struct.unpack('<Q',raw)[0]
   elif t in (9,10,11,12):assert size==12;sec,ns=struct.unpack('<qI',raw);assert ns<1000000000;rec['time']=[sec,ns]
   elif t in (13,15,16,17,22):rec['text']=raw.decode()
   attrs.append(rec);a+=size
  assert a==end
  if c==2:assert set(seen)=={1,2,15,20,21}
  if c==1:assert set(seen)=={1,2,15}
  if c==16:
   assert set(seen)=={15,18,20,21,22,23,24};clones.append(dict(path=seen[15].decode(),uuid=str(uuid.UUID(bytes=seen[20])),transid=struct.unpack('<Q',seen[21])[0],clonePath=seen[22].decode(),bytes=struct.unpack('<Q',seen[24])[0]))
  if c==15:assert set(seen)=={15,18,19}
  if c==21:assert not seen
  cmds.append(dict(offset=off,bytes=10+n,type=c,name=names[c],crc=expected,sha=sha(z[off:end]),attrs=attrs));at=end
  if c==21:break
 assert cmds[0]['type'] in (1,2)
 with tempfile.NamedTemporaryFile() as f:
  f.write(z[start:at]);f.flush();dump=subprocess.check_output([str(tool/'usr/bin/btrfs'),'receive','--dump','-f',f.name],env=env)
 lines=dump.decode().splitlines();assert len(lines)==len(cmds)-1
 assert [x.split()[0] for x in lines]==[x['name'] for x in cmds[:-1]]
 streams.append(dict(offset=start,bytes=at-start,version=version,sha=sha(z[start:at]),commands=cmds,cloneRefs=clones,officialDumpSHA=sha(dump),officialRows=len(lines)))
assert at==len(z) and len(streams)==2
print(json.dumps(dict(sourceSHA=sha(z),bytes=len(z),streams=streams),separators=(',',':')))
