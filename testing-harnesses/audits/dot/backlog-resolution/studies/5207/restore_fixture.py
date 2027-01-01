from pathlib import Path,PurePosixPath
import zipfile,hashlib,json
r=Path('fixtures/iceberg5207');a=Path('studies/5207/out/java-producer.zip');assert hashlib.sha256(a.read_bytes()).hexdigest()=='3c05736d6a2fab3ce8f5bff0cf6c64c6e2e153193512eca10da41f0947b7c893';expected={x['path']:x for x in json.loads(Path('studies/5207/out/fixture-manifest.json').read_text())}
with zipfile.ZipFile(a) as z:
 assert set(z.namelist())==set(expected)
 for name in sorted(expected):
  p=PurePosixPath(name);assert not p.is_absolute() and '..' not in p.parts and len(p.parts)==3
  b=z.read(name);q=expected[name];assert hashlib.sha256(b).hexdigest()==q['sha256'] and len(b)==q['bytes'];dst=r/p
  if dst.exists():assert dst.read_bytes()==b
  else:dst.parent.mkdir(parents=True,exist_ok=True);dst.write_bytes(b)
print('exact Java fixture',len(expected))
