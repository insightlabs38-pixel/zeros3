from pathlib import Path
import struct,sys
path,dest=map(Path,sys.argv[1:])
d=path.read_bytes()
assert d[:6]==b'\x7fELF\x02\x01'
lo=struct.unpack_from('<Q',d,40)[0]
ent,n,idx=struct.unpack_from('<HHH',d,58)
assert ent==64 and idx<n and lo+ent*n<=len(d)
def sec(i):
 at=lo+i*ent
 return struct.unpack_from('<I',d,at)[0],*struct.unpack_from('<QQ',d,at+24)
_,off,size=sec(idx);ss=d[off:off+size]
for i in range(n):
 name,off,size=sec(i)
 if ss[name:ss.index(b'\x00',name)]==b'.text':
  assert off+size<=len(d)
  dest.write_bytes(d[off:off+size]);break
else:raise ValueError('no .text')
