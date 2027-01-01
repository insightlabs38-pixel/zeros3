from pathlib import Path,PurePosixPath
import hashlib,json,zipfile,sys
out=Path('studies/5246/out');raw=out/'actual-eight-rank-cuts.zip';m=json.loads((out/'fixture-manifest.json').read_text())
def sha(b):return hashlib.sha256(b).hexdigest()
assert sha(raw.read_bytes())==m['archive_sha256'];root=Path(sys.argv[1]);root.mkdir(parents=True,exist_ok=True);rows={x['path']:x for x in m['files']}
with zipfile.ZipFile(raw)as z:
 assert len(z.namelist())==len(rows)and set(z.namelist())==set(rows)
 for name,x in rows.items():
  p=PurePosixPath(name);assert not p.is_absolute()and '..'not in p.parts and '.'not in p.parts;b=z.read(name);assert len(b)==x['bytes']and sha(b)==x['sha256'];q=root.joinpath(*p.parts);q.parent.mkdir(parents=True,exist_ok=True)
  if q.exists():assert q.read_bytes()==b
  else:q.write_bytes(b)
assert {p.relative_to(root).as_posix()for p in root.rglob('*')if p.is_file()}==set(rows)
print(json.dumps(dict(files=len(rows),archive_sha256=m['archive_sha256'],exact=True)))
