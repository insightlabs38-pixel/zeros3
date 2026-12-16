"""Zstd official CLI over pinned cURL and nginx release tar prefixes."""
import gzip
import hashlib
import json
from pathlib import Path
import subprocess
import sys

root=Path(__file__).resolve().parent.parent
folder=root/"ma4144"/"fixture"
folder.mkdir(exist_ok=True)
version=subprocess.check_output(["zstd","--version"],text=True).strip()
assert "v1.5.7" in version, version
inputs=[
    ("curl","https://curl.se/download/curl-8.24.0.tar.gz","curl-8.24.0.tar.gz",4534211,"879678355aba249bff88332d297dae28c606dbd435720faa52d166c2abf15ef4"),
    ("nginx","https://nginx.org/download/nginx-1.28.3.tar.gz","nginx-1.28.3.tar.gz",1284562,"2c96a946bfb0882a21744ed429770a2123ae1828c7c48665092993ddee91a918"),
]
shape=[("tiny",4096),("short",96<<10),("multi",384<<10),("long",3<<20)]
def digest(b):return hashlib.sha256(b).hexdigest()
allrows=[]
for family,url,name,n,sha in inputs:
    path=root/"lr621"/"corpus"/name
    if not path.is_file():
        path=folder/name
        if not path.is_file():
            p=path.with_suffix(".tmp")
            subprocess.run(["curl","-fsSL","--max-time","24","--max-filesize",str(n),url,"-o",str(p)],check=True)
            assert p.stat().st_size==n and digest(p.read_bytes())==sha
            p.replace(path)
    assert path.stat().st_size==n and digest(path.read_bytes())==sha
    with gzip.open(path,"rb") as f:
        plain=f.read(max(size for _,size in shape))
    assert len(plain)==3<<20
    arms={}
    for label,size in shape:
        p=plain[:size]
        flags=["zstd","-q","-6","-T1","--no-content-size","--zstd=wlog=22","-c"]
        z=subprocess.run(flags,input=p,capture_output=True,check=True).stdout
        assert subprocess.run(["zstd","-q","-d","-c"],input=z,capture_output=True,check=True).stdout==p
        arms[label]=(p,z)
    arms["concat"]=(arms["short"][0]+arms["long"][0],arms["short"][1]+arms["long"][1])
    for label,(p,z) in arms.items():
        fname=f"{family}-{label}.zst"
        (folder/fname).write_bytes(z)
        allrows.append(dict(family=family,arm=label,file=fname,file_sha=digest(z),size=len(z),
                            plain_sha=digest(p),plain_bytes=len(p),source=url,source_sha=sha))
out=json.dumps(dict(zstd=version,rows=allrows),indent=2)+"\n"
if "--pin" in sys.argv:
    (folder.parent/"fixture.json").write_text(out)
else:
    assert (folder.parent/"fixture.json").read_text()==out
