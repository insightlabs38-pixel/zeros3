"""Controlled related, valid tar streams with historical-like chunked layout.
Real Go source payloads; generated metadata, not an upstream OCI producer.
"""
import hashlib,io,json,pathlib,random,struct,sys,tarfile
import zstandard as z
src=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(parents=True,exist_ok=True)
pool=sorted(p for p in src.rglob('*.go') if p.is_file() and 512<=p.stat().st_size<=32768 and len(p.relative_to(src).as_posix())<96)
rng=random.Random(1672);sample=sorted(rng.sample(pool,2100))
base=[(p.relative_to(src).as_posix(),p.read_bytes())for p in sample[:2048]]
added=sample[2048:]
variant=list(base)
for i in range(12):
 p=added[i];variant.insert(23+i*137,(p.relative_to(src).as_posix(),p.read_bytes()))
for i in range(12):
 at=37+i*139;variant[at]=(variant[at][0],added[12+i].read_bytes())
del variant[937:969]
changed=list(variant)
for i in range(12):
 p=added[24+i];changed.insert(11+i*149,(p.relative_to(src).as_posix(),p.read_bytes()))
for i in range(12):
 at=51+i*151;changed[at]=(changed[at][0],added[36+i].read_bytes())
del changed[1201:1225]
c=z.ZstdCompressor(level=3,write_checksum=True,write_content_size=True)
def hash(b):return hashlib.sha256(b).hexdigest()
def build(items,name):
 tar=bytearray();wire=bytearray();toc=[]
 def frame(b):tar.extend(b);wire.extend(c.compress(b))
 for path,data in items:
  ti=tarfile.TarInfo(path);ti.size=len(data);ti.mode=0o644;ti.mtime=0
  frame(ti.tobuf(format=tarfile.USTAR_FORMAT))
  off=len(wire);frame(data);end=len(wire)
  pad=(-len(data))%512
  if pad:frame(bytes(pad))
  toc.append({'type':'reg','name':path,'size':len(data),'digest':'sha256:'+hash(data),'offset':off,'endOffset':end})
 frame(bytes(1024))
 plain=bytes(tar)
 tocb=json.dumps({'version':1,'entries':toc},sort_keys=True,separators=(',',':')).encode()
 compressed=c.compress(tocb);metaoff=len(wire)+8
 wire.extend(struct.pack('<II',0x184d2a50,len(compressed)));wire.extend(compressed)
 footer=struct.pack('<QQQQ',metaoff,len(compressed),len(tocb),1)+b'GnUlInUx'
 wire.extend(struct.pack('<II',0x184d2a50,len(footer)));wire.extend(footer)
 raw=bytes(wire)
 got=z.ZstdDecompressor().stream_reader(io.BytesIO(raw)).read()
 assert got==plain
 with tarfile.open(fileobj=io.BytesIO(plain),mode='r:')as tf:
  assert [(a.name,hash(tf.extractfile(a).read()))for a in tf]==[(p,hash(b))for p,b in items]
 for e in toc:
  assert 'sha256:'+hash(z.ZstdDecompressor().decompress(raw[e['offset']:e['endOffset']]))==e['digest']
 (out/(name+'.zst')).write_bytes(raw)
 return {'name':name,'raw_sha':hash(raw),'raw_bytes':len(raw),'tar_sha':hash(plain),'tar_bytes':len(plain),'files':len(items)}
print(json.dumps([build(base,'base'),build(variant,'variant'),build(changed,'changed')],indent=2))
