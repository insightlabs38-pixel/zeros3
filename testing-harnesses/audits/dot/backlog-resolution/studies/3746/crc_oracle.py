"""Independent libz CRC-32 concatenation over actual official sparse producer wires."""
import ctypes,ctypes.util,hashlib,json,pathlib,struct,sys,zlib
lib=ctypes.CDLL(ctypes.util.find_library('z'))
combine=lib.crc32_combine64
combine.argtypes=[ctypes.c_ulong,ctypes.c_ulong,ctypes.c_longlong]
combine.restype=ctypes.c_ulong
def repeat(data,n):
 c=zlib.crc32(data); size=len(data); out=0
 while n:
  if n&1:out=combine(out,c,size)
  n>>=1
  if n:c=combine(c,c,size);size*=2
 return out
for b in [b'\0'*4096,bytes.fromhex('12345678')*1024,b'actual CRC test']:
 for n in [0,1,2,3,17,1000]:assert repeat(b,n)==zlib.crc32(b*n)
results=[]
for row in json.load(open(sys.argv[1])):
 wire=pathlib.Path(row['path']).read_bytes()
 assert hashlib.sha256(wire).hexdigest()==row['wire_sha']
 magic,major,minor,fh,ch,bs,blocks,num,headcrc=struct.unpack_from('<I4H4I',wire)
 assert magic==0xed26ff3a and major==1 and fh==28 and ch==12 and headcrc==0
 off=fh;count=0;crc=0;full=False;chunks={}
 for _ in range(num):
  kind,res,n,total=struct.unpack_from('<2H2I',wire,off)
  data=wire[off+ch:off+total];off+=total;count+=n
  chunks[str(kind)]=chunks.get(str(kind),0)+1
  if kind==0xcac1:assert len(data)==n*bs;c=zlib.crc32(data)
  elif kind==0xcac2:assert len(data)==4;c=repeat(data*(bs//4),n)
  elif kind==0xcac3:assert not data;c=repeat(b'\0'*bs,n)
  elif kind==0xcac4:assert len(data)==4 and n==0;assert struct.unpack('<I',data)[0]==crc;full=True;continue
  else:raise AssertionError(kind)
  crc=combine(crc,c,n*bs)
 assert off==len(wire) and count==blocks and blocks*bs==row['logical'] and not full
 results.append(dict(name=row['name'],wire_sha=row['wire_sha'],logical=row['logical'],full_crc=full,expanded_crc32=crc,chunk_types=chunks))
assert results[0]['expanded_crc32']==0xb7842d46
print(json.dumps(results,sort_keys=True,indent=2))
