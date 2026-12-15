from collections import Counter
from pathlib import Path
from struct import unpack_from
from zlib import decompressobj
here=Path(__file__).resolve().parent/"tmp"
for name,want in {"ofs.pack":(14,0),"full.pack":(0,0),"default.pack":(0,14)}.items():
    raw=(here/name).read_bytes()
    assert raw[:4]==b"PACK"
    count=unpack_from(">I",raw,8)[0]
    off,kinds=12,Counter()
    for _ in range(count):
        x=raw[off]
        off+=1
        kind=(x>>4)&7
        kinds[kind]+=1
        while x&128:
            x=raw[off]
            off+=1
        if kind==6:
            x=raw[off]
            off+=1
            while x&128:
                x=raw[off]
                off+=1
        elif kind==7:
            off+=20
        d=decompressobj()
        d.decompress(raw[off:])
        assert d.eof
        end=len(raw)-len(d.unused_data)
        assert end>off
        off=end
    assert off==len(raw)-20 and count==29 and (kinds[6],kinds[7])==want
    print(f"{name} bytes={len(raw)} count={count} ofs={kinds[6]} ref={kinds[7]} exact extent")
