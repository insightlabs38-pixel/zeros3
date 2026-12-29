import ctypes as C,random,struct,json,zlib,pathlib
lib=C.CDLL('libz.so.1');f=lib.crc32_combine64;f.argtypes=[C.c_ulong,C.c_ulong,C.c_longlong];f.restype=C.c_ulong
rng=random.Random(3538);rows=[]
def oracle(crc,pat,count):
 r=zlib.crc32(pat);length=4
 while count:
  if count&1:crc=f(crc,r,length)
  count>>=1
  if count:r=f(r,r,length);length*=2
 return crc
for i in range(512):
 p=rng.randbytes(4);crc=rng.randrange(1<<32);count=rng.randrange(4096)
 want=oracle(crc,p,count);assert want==zlib.crc32(p*count,crc)
 rows.append(dict(prefix_crc=crc,pattern=list(p),count=count,expected=want))
for n in (0,1,2,3,1024,1<<24,1<<32,(3<<40)//4,(1<<50)//4,(1<<61)-1):
 for p in (bytes(4),bytes.fromhex('12345678'),rng.randbytes(4)):
  crc=rng.randrange(1<<32);rows.append(dict(prefix_crc=crc,pattern=list(p),count=n,expected=oracle(crc,p,n)))
# Actual producer spans: compare independent full CRC prefix updates.
refs=json.load(open(pathlib.Path(__file__).parent.parent/'3536/out/result.json'))
base=pathlib.Path('/workspace/scratch/59970b1bf780/zs-android-sparse3535')
for r in refs:
 b=(base/(r['name']+'-a.simg')).read_bytes();crc=0
 for s in r['spans']:
  off=s['wire_offset'];n=s['wire_bytes'];p=b[off:off+n]
  if s['kind']=='0xcac1':crc=zlib.crc32(p,crc)
  elif s['kind'] in ('0xcac2','0xcac3'):
   if not p:p=bytes(4)
   k=s['logical_bytes']//4;v=oracle(crc,p,k);rows.append(dict(prefix_crc=crc,pattern=list(p),count=k,expected=v));crc=v
 assert crc==r['expanded_crc']
print(json.dumps(rows,separators=(',',':')))
