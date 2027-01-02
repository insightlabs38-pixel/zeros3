import struct,hashlib,sys
from pathlib import Path
src,dest=map(Path,sys.argv[1:]);h=hashlib.sha256();n=written=0
with src.open('rb') as f,dest.open('wb') as o:
 while True:
  p=f.read(4)
  if not p:break
  assert len(p)==4
  k=struct.unpack('>I',p)[0];b=f.read(k);assert len(b)==k
  if n%3!=1:o.write(p+b);h.update(p+b);written+=1
  n+=1
assert n==1420044 and written==946696
print('actual subject/object occurrences',written,'bytes',dest.stat().st_size,'sha256',h.hexdigest())
