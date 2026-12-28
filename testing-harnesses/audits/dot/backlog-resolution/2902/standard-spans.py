import pathlib,struct,zlib,gzip,bz2,lzma,hashlib,json,sys,collections
def take(b,at,n):
 assert n>=0 and at>=0 and at+n<=len(b)
 return b[at:at+n],at+n
def itf(b,at,signed=False):
 a,at=take(b,at,1);x=a[0]
 if x<128:n=0;v=x
 elif x<192:n=1;v=x&63
 elif x<224:n=2;v=x&31
 elif x<240:n=3;v=x&15
 else:
  p,at=take(b,at,4);v=((x&15)<<28)|(p[0]<<20)|(p[1]<<12)|(p[2]<<4)|(p[3]&15)
  if signed and v>=1<<31:v-=1<<32
  return v,at
 p,at=take(b,at,n)
 for q in p:v=(v<<8)|q
 if signed and v>=1<<31:v-=1<<32
 return v,at
def ltf(b,at):
 a,at=take(b,at,1);x=a[0];n=0
 while n<8 and x&(128>>n):n+=1
 v=x&((1<<(7-n))-1) if n<8 else 0
 p,at=take(b,at,n)
 for q in p:v=(v<<8)|q
 return v,at
def u32(b,at):
 p,at=take(b,at,4);return struct.unpack('<I',p)[0],at
def parse(b):
 assert b[:4]==b'CRAM' and len(b)>=26
 version=tuple(b[4:6])
 if version not in ((3,0),(3,1)):return dict(version=version,status='outside v3 reference scope')
 at=26;containers=[];method=collections.defaultdict(lambda:[0,0,0]);decoded_standard=0;opaque=0;markers=0;gzip_spans=[];codec_spans=[];standard_spans=[]
 while at<len(b):
  c=at;length,at=u32(b,at);rid,at=itf(b,at,True);start,at=itf(b,at,True);span,at=itf(b,at);records,at=itf(b,at);counter,at=ltf(b,at);bases,at=ltf(b,at);nblocks,at=itf(b,at);nl,at=itf(b,at)
  assert nl<=len(b)-at and nblocks<=length
  landmarks=[]
  for _ in range(nl):v,at=itf(b,at);landmarks.append(v)
  crc,after=u32(b,at);assert zlib.crc32(b[c:at])==crc
  body=after;at=body;end=body+length;assert end<=len(b)
  offsets=[];types=[]
  for _ in range(nblocks):
   q=at;offsets.append(q-body);p,at=take(b,at,2);m,typ=p;types.append(typ)
   ident,at=itf(b,at,True);n,at=itf(b,at);plain,at=itf(b,at);payload_at=at;raw,at=take(b,at,n);crc,nxt=u32(b,at);assert nxt<=end and zlib.crc32(b[q:at])==crc;at=nxt
   method[m][0]+=1;method[m][1]+=n;method[m][2]+=plain
   if m in (4,5) and plain>0:codec_spans.append((m,payload_at,n,plain,hashlib.sha256(raw).hexdigest()))
   if plain==0:
    assert n==0;standard_spans.append((m,payload_at,plain,hashlib.sha256(b"").hexdigest()))
   elif m==0:
    assert n==plain;decoded_standard+=plain;standard_spans.append((m,payload_at,plain,hashlib.sha256(raw).hexdigest()))
   elif m in (1,2,3):
    p={1:gzip.decompress,2:bz2.decompress,3:lzma.decompress}[m](raw);assert len(p)==plain;decoded_standard+=plain
    standard_spans.append((m,payload_at,plain,hashlib.sha256(p).hexdigest()))
    if m==1:gzip_spans.append((payload_at,n,plain,hashlib.sha256(raw).hexdigest()))
   else:opaque+=n
  assert at<=end
  padding=end-at
  assert padding==0 or not containers
  assert all(x in offsets for x in landmarks)
  marker=rid==-1 and start==4542278 and records==0 and nblocks==1
  markers+=int(marker)
  containers.append(dict(at=c,header=body-c,length=length,records=records,blocks=nblocks,landmarks=len(landmarks),padding=padding,marker=marker))
  at=end
 assert at==len(b)
 return dict(version=version,status='complete framing' if markers and containers[-1]['marker'] else 'framing complete but terminal marker absent',containers=len(containers),blocks=sum(x['blocks'] for x in containers),records=sum(x['records'] for x in containers),padding=sum(x['padding'] for x in containers),methods=dict(method),decoded_standard_bytes=decoded_standard,opaque_payload_bytes=opaque,terminal=bool(markers and containers[-1]['marker']),geometry=containers,gzip_spans=gzip_spans,codec_spans=codec_spans,standard_spans=standard_spans)
out=[]
for path in sorted(pathlib.Path(sys.argv[1]).glob('*.cram')):
 b=path.read_bytes();d=dict(source=path.name,bytes=len(b),sha256=hashlib.sha256(b).hexdigest())
 try:d.update(parse(b))
 except Exception as e:d.update(status='framing verification failed',error=type(e).__name__+': '+str(e))
 out.append(d)
print(json.dumps(out,indent=2))
if len(sys.argv)>2:
 pathlib.Path(sys.argv[2]).write_text(''.join(f"{r['source']}\t{off}\t{n}\t{plain}\t{sha}\n" for r in out if r.get('terminal') for off,n,plain,sha in r['gzip_spans']))

if len(sys.argv)>3:
 pathlib.Path(sys.argv[3]).write_text(''.join(f"{r['source']}\t{m}\t{off}\t{n}\t{plain}\t{sha}\n" for r in out if r.get('terminal') for m,off,n,plain,sha in r['codec_spans']))

if len(sys.argv)>4:
 pathlib.Path(sys.argv[4]).write_text(''.join(f"{r['source']}\t{m}\t{off}\t{plain}\t{sha}\n" for r in out for m,off,plain,sha in r.get('standard_spans',[])))
