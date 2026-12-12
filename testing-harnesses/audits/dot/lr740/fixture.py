from pathlib import Path
import gzip, hashlib, random, sys
fixture=Path(sys.argv[1]);root=Path(sys.argv[2]);body=gzip.decompress(fixture.read_bytes())
assert len(body)==7964160
r=random.Random(740)
for shape in ("prefix","piecewise"):
 for v,n in enumerate((0,1<<20,3<<20,5<<20)):
  pad=r.randbytes(n)
  if shape=="prefix":out=pad+body
  else:
   mid=len(body)//2
   p2=len(pad)//2
   out=pad[:p2]+body[:mid]+pad[p2:]+body[mid:]
  path=root/f"{shape}-{v}.bin"
  path.write_bytes(out)
  print(hashlib.sha256(out).hexdigest(),path)
