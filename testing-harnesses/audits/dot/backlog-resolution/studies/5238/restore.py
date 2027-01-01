from pathlib import Path,PurePosixPath
import hashlib,json,sys,zipfile
def sha(b):return hashlib.sha256(b).hexdigest()
def restore(study,name,dest):
 out=Path(f'studies/{study}/out');m=json.loads((out/'fixture-manifest.json').read_text());raw=out/name;assert sha(raw.read_bytes())==m['archive_sha256']
 dest=Path(dest);dest.mkdir(parents=True,exist_ok=True);rows={x['path']:x for x in m['files']}
 with zipfile.ZipFile(raw) as z:
  assert set(z.namelist())==set(rows) and len(z.namelist())==len(rows)
  for name,x in rows.items():
   p=PurePosixPath(name);assert not p.is_absolute() and '..' not in p.parts and '.' not in p.parts
   b=z.read(name);assert len(b)==x['bytes'] and sha(b)==x['sha256'];q=dest.joinpath(*p.parts);q.parent.mkdir(parents=True,exist_ok=True)
   if q.exists():assert q.read_bytes()==b
   else:q.write_bytes(b)
 assert {p.relative_to(dest).as_posix() for p in dest.rglob('*') if p.is_file()}==set(rows)
 print(json.dumps(dict(study=study,files=len(rows),sha256=m['archive_sha256'],exact=True)))
if __name__=='__main__':
 restore(5236,'actual-uncompressed-ocdbt.zip',sys.argv[1]);restore(5237,'actual-compressed-ocdbt.zip',sys.argv[2])
