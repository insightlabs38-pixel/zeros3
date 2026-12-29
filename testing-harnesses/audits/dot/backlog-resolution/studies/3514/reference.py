# Reuse the independent raw SquashFS framing solely to collect actual XZ streams.
import pathlib,sys,json,hashlib,struct,lzma,zlib,collections
p=pathlib.Path(__file__).parent.parent/'3512/reference.py';s=p.read_text();exec(s[:s.index('results=[]')])
base=pathlib.Path(sys.argv[1]);d=base/'zs-squashfs3511';payloads={}
old=SQ.decode
def capture(self,p,maxsize):
 o=old(self,p,maxsize)
 if self.codec==4:payloads.setdefault(sha(p),(p,o))
 return o
SQ.decode=capture;v=SQ(d/'orig-xz128k-a.sqfs')
def walk(ref):
 n=v.inode(ref);v.xattrs(n)
 if n['ty'] in (1,8):
  for _,r,_,_ in v.directory(n):walk(r)
 elif n['ty'] in (2,9):v.file(n)
walk(v.root)
def readv(b,i):
 n=0
 for j in range(9):
  x=b[i];i+=1;n|=(x&127)<<(7*j)
  if x<128:return n,i
 raise AssertionError('VLI')
rows=[];controls=collections.Counter();all_one=True
for digest,(p,o) in sorted(payloads.items()):
 assert p[:6]==b'\xfd7zXZ\0' and p[-2:]==b'YZ'
 flags=p[6:8];assert struct.unpack('<I',p[8:12])[0]==zlib.crc32(flags);assert p[-4:-2]==flags
 hs=(p[12]+1)*4;head=p[12:12+hs];assert struct.unpack('<I',head[-4:])[0]==zlib.crc32(head[:-4]);f=head[1];i=2
 if f&64:_,i=readv(head,i)
 if f&128:_,i=readv(head,i)
 filters=[]
 for _ in range((f&3)+1):
  typ,i=readv(head,i);k,i=readv(head,i);prop=head[i:i+k];i+=k;filters.append((typ,prop.hex()))
 assert all(z==0 for z in head[i:-4]);assert filters[0][0]==0x21 and len(filters)==1
 i=12+hs;chunks=[];raw_at=0
 while True:
  ctl=p[i];i+=1
  if ctl==0:break
  if ctl in (1,2):
   n=int.from_bytes(p[i:i+2],'big')+1;i+=2;raw=p[i:i+n];i+=n;assert raw==o[raw_at:raw_at+n];chunks.append(dict(control=ctl,raw=n));raw_at+=n
  else:
   assert ctl>=128;n=((ctl&31)<<16)+int.from_bytes(p[i:i+2],'big')+1;m=int.from_bytes(p[i+2:i+4],'big')+1;i+=4;props=None
   if ctl>=192:props=p[i];i+=1
   payload=p[i:i+m];i+=m;assert payload[0]==0;chunks.append(dict(control=ctl,raw=n,compressed=m,props=props,payload_sha=sha(payload),raw_sha=sha(o[raw_at:raw_at+n])));raw_at+=n
  controls[str(ctl)]+=1
 assert raw_at==len(o)
 # Store only tiny exact source streams already present in the image, no duplicate payload data.
 all_one=all_one and len(chunks)==1 and chunks[0]['control']>=224 and chunks[0]['props']==93
 rows.append(dict(xz_sha=digest,xz_size=len(p),raw_size=len(o),raw_sha=sha(o),filters=filters,check=flags[1],chunks=chunks))
print(json.dumps(dict(streams=len(rows),one_default_reset_every_stream=all_one,controls=controls,rows=rows),indent=2))
