"""Exact multi-codec OpenZFS wire pool vs generic compression controls."""
import pathlib,sys,json,struct,hashlib,zlib,zstandard,bz2
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest();m=json.load(open('studies/4674/out/result.json'));records=[];physical=[];payloads=[];index={};encodedTotal=0;storedTotal=0;headers=bytearray();recipes=[];rawall=bytearray()
def u32(z,p):return struct.unpack_from('<I',z,p)[0]
def u64(z,p):return struct.unpack_from('<Q',z,p)[0]
for q in m['rows']:
 z=(root/q['file']).read_bytes();assert sha(z)==q['sourceSHA'];rawall+=z;at=0;writes={w['record']:w for w in q['writes']};rawrecipe=[];startHeader=len(headers)
 while at<len(z):
  h=z[at:at+312];t,decl=struct.unpack_from('<II',h);n=decl if t==0 else (u32(h,36) or ((u32(h,28)+7)//8*8)) if t==1 else writes[at]['physicalBytes'] if t==3 else 0
  p=z[at+312:at+312+n];used=writes[at]['encodedBytes'] if t==3 else n;assert used<=n and not any(p[used:]);d=p[:used];encodedTotal+=len(d);storedTotal+=n
  if d not in index:index[d]=len(payloads);payloads.append(d)
  rawrecipe.append((index[d],n-used));headers+=h;at+=312+n
 assert at==len(z);recipes.append((q['file'],q['sourceSHA'],startHeader,len(rawrecipe),rawrecipe))
# Exact bounded pool format: typed lengths, source stream identity and recipe positions.
pool=bytearray(b'ZSP1'+struct.pack('<II',len(payloads),len(recipes)))
for p in payloads:pool+=struct.pack('<I',len(p))+p
for name,digest,start,count,rec in recipes:
 b=name.encode();pool+=struct.pack('<H',len(b))+b+bytes.fromhex(digest)+struct.pack('<II',start,count)
 for i,pad in rec:pool+=struct.pack('<II',i,pad)
pool+=struct.pack('<I',len(headers))+headers
pool=bytes(pool)
def unpack(z):
 assert z[:4]==b'ZSP1';n,streams=struct.unpack_from('<II',z,4);at=12;data=[]
 for _ in range(n):size=u32(z,at);at+=4;data.append(z[at:at+size]);at+=size
 members=[]
 for _ in range(streams):
  size=struct.unpack_from('<H',z,at)[0];at+=2;name=z[at:at+size].decode();at+=size;digest=z[at:at+32].hex();at+=32;start,count=struct.unpack_from('<II',z,at);at+=8;rec=[]
  for _ in range(count):i,pad=struct.unpack_from('<II',z,at);at+=8;rec.append((i,pad))
  members.append((name,digest,start,count,rec))
 n=u32(z,at);at+=4;h=z[at:at+n];assert at+n==len(z);out=[]
 for name,digest,start,count,rec in members:
  w=bytearray()
  for j,(i,pad) in enumerate(rec):w+=h[start+312*j:start+312*(j+1)]+data[i]+bytes(pad)
  assert sha(w)==digest and w==(root/name).read_bytes();out.append(w)
 return b''.join(out)
assert unpack(pool)==rawall
c=zstandard.ZstdCompressor(level=9,write_checksum=True);generic=c.compress(rawall);structured=c.compress(pool);assert unpack(zstandard.ZstdDecompressor().decompress(structured))==rawall
print(json.dumps(dict(streams=len(recipes),records=sum(r[3] for r in recipes),originalBytes=len(rawall),payloadPhysical=storedTotal,payloadEncoded=encodedTotal,uniquePayloadBytes=sum(map(len,payloads)),uniquePayloads=len(payloads),headerBytes=len(headers),poolBytes=len(pool),poolSHA=sha(pool),poolZstd9=len(structured),genericZstd9=len(generic),poolZlib9=len(zlib.compress(pool,9)),genericZlib9=len(zlib.compress(rawall,9)),individualZstd9=sum(len(c.compress((root/q['file']).read_bytes())) for q in m['rows'])),separators=(',',':')))
