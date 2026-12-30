"""Protocol-authored v2 control using genuine zlib/Zstandard compressor outputs.
Not a kernel btrfs-send recording. Official receive --dump qualifies parsing only.
"""
import pathlib,sys,json,struct,hashlib,zlib,zstandard,uuid
owner=pathlib.Path('/tmp/zs-base235/zeros3.go').read_bytes();sha=lambda b:hashlib.sha256(b).hexdigest();assert sha(owner)=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69'
table=[]
for i in range(256):
 c=i
 for _ in range(8):c=(c>>1)^((-(c&1))&0x82f63b78)
 table.append(c)
def crc(z):
 c=0
 for b in z:c=table[(c^b)&255]^(c>>8)
 return c
def u64(x):return struct.pack('<Q',x)
def u32(x):return struct.pack('<I',x)
def cmd(t,attrs):
 body=bytearray()
 for typ,b in attrs:
  body+=struct.pack('<H',typ)
  if typ==19:assert (typ,b)==attrs[-1]
  else:body+=struct.pack('<H',len(b))
  body+=b
 hdr=struct.pack('<IHI',len(body),t,0);return struct.pack('<IHI',len(body),t,crc(hdr+body))+body
root=uuid.UUID('7010abfd-af05-4890-b001-4e0b11114658').bytes;wire=bytearray(b'btrfs-stream\0'+u32(2));wire+=cmd(1,[(15,b'v2-control'),(1,root),(2,u64(1))]);rows=[]
def add(path,raw,declared,off,n,codec,i):
 global wire
 p=path.encode();wire+=cmd(3,[(15,p),(3,u64(256+i))])
 if codec==0:assert declared==len(raw) and off==0 and n==len(raw);data=raw;wire+=cmd(15,[(15,p),(18,u64(0)),(19,data)])
 else:
  data=zlib.compress(raw,6) if codec==1 else zstandard.ZstdCompressor(level=5,write_content_size=True,write_checksum=True).compress(raw);wire+=cmd(25,[(15,p),(18,u64(0)),(27,u64(n)),(28,u64(declared)),(29,u64(off)),(30,u32(codec)),(31,u32(0)),(19,data)])
 native=(raw[:declared]+bytes(max(0,declared-len(raw))))[off:off+n];assert len(native)==n;rows.append(dict(path=path,codec=codec,rawBytes=len(raw),rawSHA=sha(raw),declared=declared,offset=off,size=n,sha=sha(native),encodedBytes=len(data),encodedSHA=sha(data)))
add('large-raw',owner[123:123+100000],100000,0,100000,0,1)
add('zlib-slice',owner[400:400+131072],131072,4096,65536,1,2)
add('zstd-slice',owner[800:800+131072],131072,8192,65536,2,3)
add('zlib-extend',owner[1200:1200+65536],131072,61440,16384,1,4)
add('zstd-truncate',owner[1600:1600+131072],65536,0,32768,2,5)
wire+=cmd(21,[]);pathlib.Path(sys.argv[1]).write_bytes(wire);print(json.dumps(dict(sourceSHA=sha(wire),bytes=len(wire),rows=rows),separators=(',',':')))
