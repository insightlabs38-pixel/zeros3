"""Restore only reviewed fixture paths with immutable object hashes."""
from pathlib import Path, PurePosixPath
import argparse,hashlib,tarfile
p=argparse.ArgumentParser();p.add_argument("archive",type=Path);p.add_argument("manifest",type=Path);p.add_argument("output",type=Path);p.add_argument("--strict",action="store_true")
a=p.parse_args()
d={}
for row in a.manifest.read_text().splitlines():
    sha,path=row.split("\t")
    key=PurePosixPath(path)
    if key.is_absolute() or ".." in key.parts or not path.startswith(("testdata/","testing-harnesses/")):
        raise SystemExit("invalid fixture manifest path")
    assert path not in d
    d[path]=sha
ok=set()
def expect(b,sha):
    return hashlib.sha1(f"blob {len(b)}\0".encode()+b).hexdigest()==sha
with tarfile.open(a.archive,"r:gz") as t:
    for x in t:
        path=x.name.partition("/")[2]
        if path not in d or not x.isfile():continue
        b=t.extractfile(x).read()
        if not expect(b,d[path]):continue
        dst=a.output/path
        if dst.exists():
            if not dst.is_file() or dst.is_symlink() or not expect(dst.read_bytes(),d[path]):
                raise SystemExit("fixture already present with other content: "+path)
        else:
            dst.parent.mkdir(parents=True,exist_ok=True)
            dst.write_bytes(b)
        ok.add(path)
for path in d.keys()-ok:
    local=a.output/path
    if local.is_file() and not local.is_symlink() and expect(local.read_bytes(),d[path]):
        ok.add(path)
print(f"exact fixture blobs {len(ok)}/{len(d)}")
for path in sorted(d.keys()-ok):print("not available in base:",path)
if a.strict and ok!=d.keys():raise SystemExit(2)
