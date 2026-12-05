"""Wrap a publicly released real streaming Brotli stream in valid one-page Parquet."""
import hashlib,pathlib,struct,sys
import pyarrow as pa,pyarrow.parquet as pq
raw,q=map(pathlib.Path,sys.argv[1:])
p=raw.read_bytes(); assert hashlib.sha256(p).hexdigest()=='e1453b0b740b3439551f76ff4638fdf817ba7c8ed255f02c55d43710beea2adb'
uncomp=300000; width=50; n=uncomp//width
def uv(v):
 b=bytearray()
 while v>=128:b.append((v&127)|128);v>>=7
 b.append(v);return bytes(b)
def z(v):return uv(v<<1 if v>=0 else (-v<<1)-1)
def st(*fields):
 out=bytearray();prev=0
 for f,t,v in fields:
  d=f-prev
  if 0<d<16:out.append(d<<4|t)
  else:out.append(t);out.extend(z(f))
  prev=f;out.extend(v)
 out.append(0);return bytes(out)
def arr(t,x):
 return (bytes([len(x)<<4|t]) if len(x)<15 else bytes([240|t])+uv(len(x)))+b''.join(x)
def bin(x):return uv(len(x))+x
dh=st((1,5,z(n)),(2,5,z(0)),(3,5,z(3)),(4,5,z(3)))
ph=st((1,5,z(0)),(2,5,z(uncomp)),(3,5,z(len(p))),(5,12,dh))
root=st((4,8,bin(b'schema')),(5,5,z(1)))
leaf=st((1,5,z(7)),(2,5,z(width)),(3,5,z(0)),(4,8,bin(b'payload')))
md=st((1,5,z(7)),(2,9,arr(5,[z(0),z(3)])),(3,9,arr(8,[bin(b'payload')])),(4,5,z(4)),
      (5,6,z(n)),(6,6,z(uncomp+len(ph))),(7,6,z(len(p)+len(ph))),(9,6,z(4)))
cc=st((2,6,z(4)),(3,12,md))
rg=st((1,9,arr(12,[cc])),(2,6,z(uncomp+len(ph))),(3,6,z(n)))
meta=st((1,5,z(1)),(2,9,arr(12,[root,leaf])),(3,6,z(n)),(4,9,arr(12,[rg])))
q.write_bytes(b'PAR1'+ph+p+meta+struct.pack('<I',len(meta))+b'PAR1')
tbl=pq.read_table(q)
vals=bytes(tbl['payload'].chunk(0).buffers()[1])
assert len(vals)==uncomp and hashlib.sha256(vals).hexdigest()=='bc3e620153394598da917fbce992449a40885406cb66cb0dda25c5eed69c7dde'
print(q.name,q.stat().st_size,hashlib.sha256(q.read_bytes()).hexdigest())
