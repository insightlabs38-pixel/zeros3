import json,struct,hashlib,sys
from pathlib import Path
p=Path(sys.argv[1]);raw=p.read_bytes();n=struct.unpack_from("<Q",raw)[0];h=json.loads(raw[8:8+n]); keys=[k for k in h if k!="__metadata__"]
last=keys[-1];a,b=h[last]["data_offsets"];assert b==len(raw)-8-n
del h[last]
enc=json.dumps(h,separators=(",",":")).encode();enc+=b" "*((-len(enc))%8)
out=struct.pack("<Q",len(enc))+enc+raw[8+n:8+n+a]
target=p.with_name("different-layout.safetensors");target.write_bytes(out)
print(last,target.name,len(out),hashlib.sha256(out).hexdigest())
