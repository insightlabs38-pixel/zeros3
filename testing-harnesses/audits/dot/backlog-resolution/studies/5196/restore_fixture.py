from pathlib import Path,PurePosixPath
import zipfile,hashlib,json
r=Path('fixtures/iceberg5196');a=Path('studies/5196/out/java-producer.zip');assert hashlib.sha256(a.read_bytes()).hexdigest()=='c8fa780b94598a32df65db14509df481f5c821227429d0e35e678b893e7cf7c7';expected={x['path']:x for x in json.loads(Path('studies/5196/out/fixture-manifest.json').read_text())}
with zipfile.ZipFile(a) as z:
 assert set(z.namelist())==set(expected)
 for name in sorted(expected):
  p=PurePosixPath(name);assert not p.is_absolute() and '..' not in p.parts and len(p.parts)==3
  b=z.read(name);q=expected[name];assert hashlib.sha256(b).hexdigest()==q['sha256'] and len(b)==q['bytes'];dst=r/p
  if dst.exists():assert dst.read_bytes()==b
  else:dst.parent.mkdir(parents=True,exist_ok=True);dst.write_bytes(b)
print('exact Java fixture',len(expected))
