from pathlib import Path
from collections import Counter
from hashlib import sha256
import json,struct,sys,zlib

sys.path.insert(0,str(Path(__file__).parent.parent/"lr818"))
from ordinal_extent import crc32c

def field(x,bits):
    assert 0<=x<1<<bits
    return x.to_bytes(bits//8,"little")

def u(fmt,b,o):
    return struct.unpack_from("<"+fmt,b,o)[0]

def original_index(f):
    raw=f.read_bytes()
    footer=raw[-64:]
    assert raw[:4]==b"ZSPK" and footer[:4]==b"ZSPF"
    version=u("H",raw,4)
    assert version in (1,2) and version==u("H",footer,4)
    assert sha256(memoryview(raw)[:-64]).digest()==footer[24:56]
    assert f.stem==footer[24:56].hex()
    assert crc32c(footer[:60])==u("I",footer,60)
    n,at=struct.unpack_from("<QQ",footer,8)
    index=raw[at:-64]
    assert len(index)==52*n and crc32c(index)==u("I",footer,56)
    return index,at,44 if version==1 else 16,version,len(raw)

def encode(index,end,rh):
    sha=bytearray();cols=bytearray();step=16
    for q in range(0,len(index),52):
        row=index[q:q+52]
        off,stored,logical,codec=struct.unpack_from("<QIIB",row,32)
        assert off==step+rh and row[49:]==b"\0"*3
        sha+=row[:32]
        cols+=field(stored,24)+field(logical,24)+bytes([codec])
        step=off+stored
    assert step==end and len(sha)*7==len(cols)*32
    return bytes(sha),bytes(cols)

def decode(sha,cols,end,rh):
    out=bytearray();step=16
    assert len(sha)*7==len(cols)*32
    for i in range(len(sha)//32):
        m=cols[i*7:i*7+7]
        stored=int.from_bytes(m[:3],"little")
        logical=int.from_bytes(m[3:6],"little")
        off=step+rh
        out+=sha[32*i:32*(i+1)]+struct.pack("<QII",off,stored,logical)+m[6:]+b"\0"*3
        step=off+stored
    assert step==end
    return bytes(out)

def group(root):
    root=Path(root)
    paths=sorted(root.glob("packs/*.pack"))+sorted(root.glob("tiers/*/packs/*.pack"))
    assert paths
    total=Counter()
    for f in paths:
        old,end,rh,ver,size=original_index(f)
        full,columns=encode(old,end,rh)
        assert decode(full,columns,end,rh)==old
        z1=zlib.compress(columns,1)
        z6=zlib.compress(columns,6)
        zAll=zlib.compress(old,1)
        assert decode(full,zlib.decompress(z1),end,rh)==old
        assert decode(full,zlib.decompress(z6),end,rh)==old
        assert zlib.decompress(zAll)==old
        total.update(packs=1,records=len(old)//52,pack_file_bytes=size,index_bytes=len(old))
        total[f"packs_v{ver}"]+=1
        for name,b in {
          "new_fixed":len(full)+len(columns)+12,
          "new_columns_level1":len(full)+min(len(z1),len(columns))+12,
          "new_columns_level6":len(full)+min(len(z6),len(columns))+12,
          "compress_row_major_level1":min(len(zAll),len(old))+12,
        }.items():
            total[name]+=min(len(old),b)
    total["locator_file_bytes"]=sum(f.stat().st_size for f in root.glob("locator/*.zlr"))
    return dict(total)

if __name__=="__main__":
    out={}
    for spec in sys.argv[1:]:
        n,p=spec.split("=",1);out[n]=group(p)
    print(json.dumps(out,sort_keys=True,indent=2))
