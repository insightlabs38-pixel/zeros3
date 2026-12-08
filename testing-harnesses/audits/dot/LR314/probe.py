import hashlib, os, random, struct, sys, tempfile, zlib
from pathlib import Path
P, B = 16384, 4096
MAGIC=b"L314"

def loc(p,n,g):
 if not g:
  o=p*(P+8)
  return o,o+n
 q,r=divmod(p,g)
 o=q*(g*P+B)
 return o+r*P, o+g*P+8*r

def page(n,i):
 return hashlib.shake_128(struct.pack("<Q",i)).digest(n)
def tag(b,i): return MAGIC+struct.pack("<I",zlib.crc32(b,zlib.crc32(struct.pack("<Q",i))))
def touched(o,n): return set(range(o//B, (o+n-1)//B+1))

def run(tmp, objects, stripe):
 callsr=callsw=resident=lower=logical=checks=0
 for j,items in enumerate(objects):
  path=tmp/str(j)
  blocks=set()
  fd=os.open(path,os.O_RDWR|os.O_CREAT|os.O_EXCL,0o600)
  for i,n in items:
   a,b=loc(i,n,stripe)
   data=page(n,i)
   blocks|=touched(a,n)|touched(b,8)
   if stripe:
    assert os.pwrite(fd,data,a)==n
    assert os.pwrite(fd,tag(data,i),b)==8
    callsw+=2
   else:
    assert os.pwrite(fd,data+tag(data,i),a)==n+8
    callsw+=1
  os.fsync(fd)
  os.close(fd)
  fd=os.open(path,os.O_RDONLY)
  for i,n in items:
   a,b=loc(i,n,stripe)
   if stripe:
    data=os.pread(fd,n,a); q=os.pread(fd,8,b)
    callsr+=2
   else:
    v=os.pread(fd,n+8,a); data,q=v[:n],v[n:]
    callsr+=1
   assert data==page(n,i) and q==tag(data,i)
   checks+=1
  have={i for i,_ in items}
  miss=next(i for i in range(max(have)+2) if i not in have)
  _,where=loc(miss,P,stripe)
  assert os.pread(fd,8,where)[:4]!=MAGIC
  os.close(fd)
  st=path.stat()
  resident+=st.st_blocks*512
  logical+=st.st_size
  lower+=len(blocks)*B
  path.unlink()
 return resident,lower,logical,callsr,callsw,checks

if __name__ == "__main__":
 trace=Path(sys.argv[1]).read_bytes()
 assert hashlib.sha256(trace).hexdigest()=="1e4c512925a1eec51fba18d0bca09e96a6cbcdf8d069a39475233983171cd400"
 ids=sorted({int(l.split(b";")[1]) for l in trace.splitlines()})
 r=random.Random(314)
 cases={
  "dense": [[(i,P) for i in range(1024)]],
  "every-other": [[(i*2,P) for i in range(512)]],
  "stride-64": [[(i*64,P) for i in range(128)]],
  "clustered-4-of-64": [[(j*64+i*7,P) for j in range(64) for i in range(4)]],
  "clustered-16-of-64": [[(j*64+i*3,P) for j in range(32) for i in range(16)]],
  "one-page-per-object": [[(i*17,P)] for i in range(64)],
  "partial-final": [[(i*3,P) for i in range(18)]+[(90,2191)]],
  "artifact-id-x8": [[(i*8,P) for i in ids]],
  "uniform-sparse": [[(i,P) for i in sorted(r.sample(range(8192),384))]],
 }
 print("fixture\tstripe\tphysical\tdataBlockLower\tlogical\tpread\tpwrite\texactPages")
 with tempfile.TemporaryDirectory(dir=Path(__file__).parent) as tmp:
  for label, objects in cases.items():
   for stripe in (0,16,64,256):
    print(label,stripe,*run(Path(tmp),objects,stripe),sep="\t")
