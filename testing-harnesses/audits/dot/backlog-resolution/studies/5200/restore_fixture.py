from pathlib import Path,PurePosixPath
import zipfile,hashlib,json
r=Path('fixtures/iceberg5200');a=Path('studies/5200/out/java-producer.zip');assert hashlib.sha256(a.read_bytes()).hexdigest()=='f1c4045a13caf63321cc6605a4e0d30676d355f6dc87a99768d598db7970da0f';expected={x['path']:x for x in json.loads(Path('studies/5200/out/fixture-manifest.json').read_text())}
with zipfile.ZipFile(a) as z:
 assert set(z.namelist())==set(expected)
 for name in sorted(expected):
  p=PurePosixPath(name);assert not p.is_absolute() and '..' not in p.parts and len(p.parts)==3
  b=z.read(name);q=expected[name];assert hashlib.sha256(b).hexdigest()==q['sha256'] and len(b)==q['bytes'];dst=r/p
  if dst.exists():assert dst.read_bytes()==b
  else:dst.parent.mkdir(parents=True,exist_ok=True);dst.write_bytes(b)
print('exact Java fixture',len(expected))
