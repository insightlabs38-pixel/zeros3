"""Independent protocol-authored v2 wire, exact encoded producer and logical slice proof."""
import pathlib,sys,json,struct,hashlib,zlib,zstandard
z=pathlib.Path(sys.argv[1]).read_bytes();sha=lambda b:hashlib.sha256(b).hexdigest();q=json.load(open('studies/4658/out/result.json'));assert sha(z)==q['sourceSHA'];assert z[:13]==b'btrfs-stream\0' and struct.unpack_from('<I',z,13)[0]==2
table=[]
for i in range(256):
 c=i
 for _ in range(8):c=(c>>1)^((-(c&1))&0x82f63b78)
 table.append(c)
def crc(raw):
 c=0
 for x in raw:c=table[(c^x)&255]^(c>>8)
 return c
u=lambda z:struct.unpack('<Q',z)[0];i=lambda z:struct.unpack('<I',z)[0];at=17;commands=[];rows=[]
while at<len(z):
 n,c,expected=struct.unpack_from('<IHI',z,at);end=at+10+n;assert end<=len(z) and crc(z[at:at+6]+bytes(4)+z[at+10:end])==expected;a=at+10;meta={};attrs=[]
 while a<end:
  typ=struct.unpack_from('<H',z,a)[0];a+=2
  if typ==19:size=end-a
  else:size=struct.unpack_from('<H',z,a)[0];a+=2
  assert typ not in meta and 0<typ<=31 and a+size<=end;data=z[a:a+size];meta[typ]=data;attrs.append(dict(type=typ,offset=a,bytes=size,sha=sha(data)));a+=size
 commands.append(dict(type=c,offset=at,bytes=10+n,crc=expected,sha=sha(z[at:end]),attrs=attrs))
 if c in (15,25):
  name=meta[15].decode();reference=next(x for x in q['rows'] if x['path']==name);data=meta[19];assert sha(data)==reference['encodedSHA'];codec=0 if c==15 else i(meta[30])
  if codec==0:raw=data;declared=len(raw);off=0;size=len(raw)
  else:
   assert i(meta[31])==0;declared=u(meta[28]);off=u(meta[29]);size=u(meta[27]);assert off+size<=declared
   if codec==1:d=zlib.decompressobj();raw=d.decompress(data)+d.flush();assert d.eof and not d.unused_data and not d.unconsumed_tail
   else:assert codec==2;d=zstandard.ZstdDecompressor().decompressobj();raw=d.decompress(data)+d.flush();assert d.eof and not d.unused_data
  value=(raw[:declared]+bytes(max(0,declared-len(raw))))[off:off+size];assert sha(raw)==reference['rawSHA'] and sha(value)==reference['sha'] and len(value)==reference['size'];rows.append(dict(path=name,codec=codec,declared=declared,rawBytes=len(raw),rawSHA=sha(raw),offset=off,size=size,sha=sha(value),encodedBytes=len(data),encodedSHA=sha(data),commandOffset=at))
 at=end
 if c==21:assert at==len(z) and not meta;break
assert len(rows)==5
print(json.dumps(dict(sourceSHA=sha(z),bytes=len(z),version=2,commands=commands,rows=rows),separators=(',',':')))
