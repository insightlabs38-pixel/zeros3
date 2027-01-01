from pathlib import Path,PurePosixPath
import hashlib,json,zipfile,sys
target=Path(sys.argv[1])/'lineage_v3';out=Path(sys.argv[2])
m=json.loads((out/'fixture-manifest.json').read_text());a=out/'java-producer.zip';assert hashlib.sha256(a.read_bytes()).hexdigest()==m['archive_sha256']
with zipfile.ZipFile(a) as z:
 assert set(z.namelist())=={r['path'] for r in m['files']}
 for r in m['files']:
  p=PurePosixPath(r['path']);assert not p.is_absolute() and len(p.parts)==2 and p.parts[0] in ('metadata','data') and '..' not in p.parts
  b=z.read(str(p));assert len(b)==r['bytes'] and hashlib.sha256(b).hexdigest()==r['sha256']
  dst=target/p
  if dst.exists():assert dst.read_bytes()==b
  else:dst.parent.mkdir(parents=True,exist_ok=True);dst.write_bytes(b)
print('exact Java fixture',len(m['files']))
