from pathlib import Path,PurePosixPath
import json,hashlib,zipfile,sys
def sha(b):return hashlib.sha256(b).hexdigest()
out=Path('studies/5276/out');m=json.loads((out/'fixture-manifest.json').read_text());raw=out/'actual-compound-nifti.zip';assert sha(raw.read_bytes())==m['archive_sha256'];root=Path(sys.argv[1]);root.mkdir(exist_ok=False);files={x['path']:x for x in m['files']}
with zipfile.ZipFile(raw)as z:
 assert len(z.namelist())==len(files)and set(z.namelist())==set(files)
 for name,x in files.items():
  p=PurePosixPath(name);assert not p.is_absolute()and '..'not in p.parts and '.'not in p.parts;b=z.read(name);assert len(b)==x['bytes']and sha(b)==x['sha256'];q=root.joinpath(*p.parts);q.parent.mkdir(parents=True,exist_ok=True);q.write_bytes(b)
print(json.dumps(dict(files=len(files),archive_sha256=m['archive_sha256'],exact=True)))
