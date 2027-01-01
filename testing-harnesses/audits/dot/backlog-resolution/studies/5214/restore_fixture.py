from pathlib import Path,PurePosixPath
import hashlib,zipfile,json,sys
out=Path('studies/5214/out');root=Path(sys.argv[1]);rows=json.loads((out/'oracle.json').read_text())
a=out/'actual-transcodes.zip';expected=(out/'producer.txt').read_text().split()[-1];assert hashlib.sha256(a.read_bytes()).hexdigest()==expected
with zipfile.ZipFile(a) as z:
 assert set(z.namelist())=={x['path'] for x in rows}
 for x in rows:
  p=PurePosixPath(x['path']);assert not p.is_absolute() and '..' not in p.parts and len(p.parts)==3 and p.parts[0] in ('scale','typed') and p.parts[1] in ('null','snappy','zstandard')
  b=z.read(str(p));assert len(b)==x['bytes'] and hashlib.sha256(b).hexdigest()==x['sha256']
  f=root/p
  if f.exists():assert f.read_bytes()==b
  else:f.parent.mkdir(parents=True,exist_ok=True);f.write_bytes(b)
print('exact actual external transcodes',len(rows))
