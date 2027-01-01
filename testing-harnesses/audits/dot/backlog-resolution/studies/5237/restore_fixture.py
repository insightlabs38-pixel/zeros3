from pathlib import Path,PurePosixPath
import json,hashlib,zipfile,sys
sys.path.insert(0,str(Path('studies/5236').resolve()))
from read import sha
def main():
 out=Path('studies/5237/out');raw=out/'actual-compressed-ocdbt.zip';m=json.loads((out/'fixture-manifest.json').read_text());assert sha(raw.read_bytes())==m['archive_sha256'];expected={x['path']:x for x in m['files']};root=Path(sys.argv[1]);root.mkdir(exist_ok=False)
 with zipfile.ZipFile(raw) as z:
  assert len(z.namelist())==len(expected) and set(z.namelist())==set(expected)
  for name in z.namelist():
   p=PurePosixPath(name);assert not p.is_absolute() and '..' not in p.parts and '.' not in p.parts
   b=z.read(name);x=expected[name];assert len(b)==x['bytes'] and sha(b)==x['sha256']
   q=root.joinpath(*p.parts);q.parent.mkdir(parents=True,exist_ok=True);q.write_bytes(b)
 print(json.dumps(dict(files=len(expected),bytes=sum(x['bytes'] for x in expected.values()),archive_sha256=m['archive_sha256'],exact=True)))
if __name__=='__main__':main()
