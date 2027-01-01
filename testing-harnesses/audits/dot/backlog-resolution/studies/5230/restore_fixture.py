from pathlib import Path,PurePosixPath
import json,hashlib,zipfile,sys
out=Path('studies/5230/out');dest=Path(sys.argv[1]);dest.mkdir(parents=True,exist_ok=True);m=json.loads((out/'fixture-manifest.json').read_text());a=out/'actual-safetensors-cuts.zip';assert hashlib.sha256(a.read_bytes()).hexdigest()==m['archive_sha256']
with zipfile.ZipFile(a) as z:
 assert set(z.namelist())=={r['path'] for r in m['files']}
 for r in m['files']:
  p=PurePosixPath(r['path']);assert not p.is_absolute() and '..' not in p.parts and len(p.parts) in (1,2)
  b=z.read(str(p));assert len(b)==r['bytes'] and hashlib.sha256(b).hexdigest()==r['sha256'];target=dest/p
  if target.exists():assert target.read_bytes()==b
  else:target.parent.mkdir(parents=True,exist_ok=True);target.write_bytes(b)
print('exact Safetensors cuts',len(m['files']))
