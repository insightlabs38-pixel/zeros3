"""Exact meshopt attribute wire recipe from independently verified prefilter
bytes. Research only: no inferred missing on-wire choices."""
import hashlib,json,pathlib,struct,sys,zlib
import zstandard as zstd
root=pathlib.Path(sys.argv[1])
manifest=pathlib.Path(__file__).parents[1]/'4158'/'out'/'fixture-manifest.json'
fixtures=json.loads(manifest.read_text())
def sha(b):return hashlib.sha256(b).hexdigest()
class Cursor:
 def __init__(self,b):self.b=b;self.p=0
 def read(self,n):
  if n<0 or n>len(self.b)-self.p:raise ValueError('extent')
  v=self.b[self.p:self.p+n];self.p+=n;return v
def zig(x,bits):
 mask=(1<<bits)-1;return ((x<<1)^(mask if x&(1<<(bits-1)) else 0))&mask
def rol(x,r):return ((x<<r)|(x>>((32-r)&31)))&0xffffffff
def derive(raw,prior,n,stride,channels):
 # Each lane contains packed original deltas before the group mode encoding.
 d=[bytearray(n) for _ in range(stride)]
 for i in range(n):
  row=raw[i*stride:(i+1)*stride]
  for k in range(0,stride,4):
   mode=channels[k//4] if channels else 0
   if mode&15==0:
    for j in range(k,k+4):d[j][i]=zig((row[j]-prior[j])&255,8)
   elif mode&15==1:
    for j in (k,k+2):
     x=zig((int.from_bytes(row[j:j+2],'little')-int.from_bytes(prior[j:j+2],'little'))&65535,16)
     d[j][i]=x&255;d[j+1][i]=x>>8
   elif mode&15==2:
    x=rol(int.from_bytes(row[k:k+4],'little')^int.from_bytes(prior[k:k+4],'little'),mode>>4)
    for j in range(4):d[k+j][i]=(x>>(8*j))&255
   else:raise ValueError('channel')
  prior[:]=row
 return d
def unpack_group(cur,width):
 if width==0:return bytes(16),0
 if width==8:return cur.read(16),0
 packed=cur.read(2*width);mask=(1<<width)-1;vals=bytearray();force=0
 for i in range(16):
  bit=i*width;shift=bit%8 if width==1 else 8-width-bit%8
  x=(packed[bit//8]>>shift)&mask
  if x==mask:
   x=cur.read(1)[0]
   if x<mask:force|=1<<i
  vals.append(x)
 return bytes(vals),force
def pack_group(vals,width,force):
 if width==0:
  assert not any(vals) and force==0;return b''
 if width==8:assert force==0;return vals
 mask=(1<<width)-1;p=bytearray(2*width);spill=bytearray()
 for i,x in enumerate(vals):
  bit=i*width;shift=bit%8 if width==1 else 8-width-bit%8
  q=mask if x>=mask or force>>i&1 else x
  p[bit//8]|=q<<shift
  if q==mask:spill.append(x)
 return bytes(p+spill)
def recipe(wire,raw,count,stride):
 version=wire[0]&15;assert wire[0] in (0xa0,0xa1)
 tailSize=stride+(stride//4 if version else 0);padded=max(tailSize,24 if version else 32);end=len(wire)-padded
 tail=wire[end:];prior=bytearray(tail[padded-tailSize:padded-tailSize+stride]);channels=tail[padded-tailSize+stride:]
 data=Cursor(wire[1:end]);payload=bytearray()
 rows=min((8192//stride)&~15,256);table=[[0,2,4,8],[0,1,2,4],[1,2,4,8]];forced=0;padvals=0;ng=0
 for start in range(0,count,rows):
  n=min(rows,count-start);groups=(n+15)//16;headers=(groups+3)//4
  deltas=derive(raw[start*stride:(start+n)*stride],prior,n,stride,channels)
  control=data.read(stride//4) if version else bytes(stride//4)
  if version:payload+=control
  for lane in range(stride):
   mode=(control[lane//4]>>(2*(lane%4)))&3
   if mode==2:assert not any(deltas[lane]);continue
   if mode==3:assert data.read(n)==deltas[lane];continue
   header=data.read(headers);payload+=header
   for g in range(groups):
    width=table[mode+1 if version else 0][(header[g//4]>>(2*(g%4)))&3]
    vals,force=unpack_group(data,width);valid=min(16,n-16*g)
    assert vals[:valid]==deltas[lane][16*g:16*g+valid]
    if width:
     unused=vals[valid:];payload+=unused;padvals+=len(unused)
    if width in (1,2,4):
     payload+=struct.pack('<H',force);forced+=force.bit_count()
    ng+=1
 assert data.p==len(data.b)
 # Explicit source geometry; exact original wire size and SHA are external.
 return b'MVR1'+bytes([version])+struct.pack('<IQ',stride,count)+tail+payload,dict(groups=ng,noncanonicalSentinels=forced,paddingDeltas=padvals)
def replay(rec,raw):
 c=Cursor(rec);assert c.read(4)==b'MVR1';version=c.read(1)[0];stride,count=struct.unpack('<IQ',c.read(12))
 assert len(raw)==stride*count
 tailSize=stride+(stride//4 if version else 0);padded=max(tailSize,24 if version else 32)
 tail=c.read(padded);prior=bytearray(tail[padded-tailSize:padded-tailSize+stride]);channels=tail[padded-tailSize+stride:]
 rows=min((8192//stride)&~15,256);table=[[0,2,4,8],[0,1,2,4],[1,2,4,8]];out=bytearray([0xa0|version])
 for start in range(0,count,rows):
  n=min(rows,count-start);groups=(n+15)//16;headers=(groups+3)//4
  deltas=derive(raw[start*stride:(start+n)*stride],prior,n,stride,channels)
  control=c.read(stride//4) if version else bytes(stride//4)
  if version:out+=control
  for lane in range(stride):
   mode=(control[lane//4]>>(2*(lane%4)))&3
   if mode==2:assert not any(deltas[lane]);continue
   if mode==3:out+=deltas[lane];continue
   header=c.read(headers);out+=header
   for g in range(groups):
    width=table[mode+1 if version else 0][(header[g//4]>>(2*(g%4)))&3]
    valid=min(16,n-16*g);v=bytes(deltas[lane][16*g:16*g+valid])+(c.read(16-valid) if width else bytes(16-valid))
    force=struct.unpack('<H',c.read(2))[0] if width in (1,2,4) else 0
    out+=pack_group(v,width,force)
 assert c.p==len(rec)
 return bytes(out+tail)
rows=[];z=zstd.ZstdCompressor(level=3)
wireDict={};semanticDict={};recipeDict={}
for r in fixtures:
 wire=(root/r['wire']).read_bytes();raw=(root/r['decoded']).read_bytes();assert sha(wire)==r['wireSHA'] and sha(raw)==r['decodedSHA']
 rec,stats=recipe(wire,raw,r['count'],r['stride']);assert replay(rec,raw)==wire
 # Count explicit independent source and wire digests, size values.
 overhead=64+16
 zrec=z.compress(rec);zraw=z.compress(raw);zwire=z.compress(wire)
 wireDict.setdefault(r['wireSHA'],len(zwire)+40)
 semanticDict.setdefault(r['decodedSHA'],len(zraw)+40)
 recipeDict.setdefault(r['wireSHA'],len(zrec)+overhead)
 rows.append(dict(name=r['name'],filter=r['filter'],version=r['version'],wireBytes=len(wire),wireSHA=r['wireSHA'],sourceSHA=r['decodedSHA'],decodedBytes=len(raw),recipeBytes=len(rec),recipeSHA=sha(rec),recipeZstd3=len(zrec)+overhead,recipeZlib6=len(zlib.compress(rec,6))+overhead,wireZstd3=len(zwire)+40,semanticZstd3=len(zraw)+40,**stats))
# Economic arms: every unique original wire vs already-resident semantic source
# incremental only, versus charging unique decoded sources too. Not native.
print(json.dumps(dict(rows=rows,uniqueWire=len(wireDict),uniqueSemantic=len(semanticDict),wireDictionary=sum(wireDict.values()),recipeDictionary=sum(recipeDict.values()),semanticDictionary=sum(semanticDict.values())),indent=2,sort_keys=True))
