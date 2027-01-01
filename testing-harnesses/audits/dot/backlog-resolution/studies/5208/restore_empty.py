from pathlib import Path,PurePosixPath
import zipfile,json,hashlib
r=Path('fixtures/iceberg5208');a=Path('studies/5208/out/empty-java.zip');assert hashlib.sha256(a.read_bytes()).hexdigest()=='12d19c29745319d913c74c26f99bdaadff536b658f1c6c7fdf041dc8e6fbfc5e';m={x['path']:x for x in json.loads(Path('studies/5208/out/empty-manifest.json').read_text())}
with zipfile.ZipFile(a) as z:
 assert set(z.namelist())==set(m)
 for name,x in m.items():
  p=PurePosixPath(name);assert not p.is_absolute() and '..' not in p.parts;b=z.read(name);assert len(b)==x['bytes'] and hashlib.sha256(b).hexdigest()==x['sha256'];d=r/p
  if d.exists():assert d.read_bytes()==b
  else:d.parent.mkdir(parents=True,exist_ok=True);d.write_bytes(b)
