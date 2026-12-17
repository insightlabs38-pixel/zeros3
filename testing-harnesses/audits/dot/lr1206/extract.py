from pathlib import Path
import hashlib
import sys
src,out=map(Path,sys.argv[1:])
raw=src.read_bytes()
assert hashlib.sha1(f"blob {len(raw)}\0".encode()+raw).hexdigest()=="9ad1f5781e42094dc7573beacee8df0a469fac7a"
s=raw.decode()
a=s.index("type remoteCleaning struct {")
b=s.index("func remoteKeyChars",a)
out.write_text('package main\nimport ("time"; "math"; "errors"; "cmp")\n'+s[a:b])
