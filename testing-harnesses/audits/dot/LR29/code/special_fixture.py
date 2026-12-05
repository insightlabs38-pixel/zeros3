"""Construct same valid three-frame archive and a standard skippable metadata frame."""
from pathlib import Path
import struct,sys
p=Path(sys.argv[1]); out=Path(sys.argv[2]); out.mkdir(exist_ok=True)
names=('lua','synthetic-raw-frame','lua-next')
meta=b'zerOS3 range reproduction'
skip=struct.pack('<II',0x184D2A50,len(meta))+meta
(out/'mix-frames.tar').write_bytes(b''.join((p/f'{n}.tar').read_bytes() for n in names))
a,b,c=((p/f'{n}.tar.zst').read_bytes() for n in names)
(out/'mix-frames.tar.zst').write_bytes(a+skip+b+c)
