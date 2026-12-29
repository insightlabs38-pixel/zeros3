import json,pathlib,gzip,hashlib,sys
m=json.load(open(sys.argv[1]));base=pathlib.Path(sys.argv[2]);fixtures=pathlib.Path(sys.argv[3])
for s in m['stages']:
 out=base/s['stage'];out.mkdir(parents=True,exist_ok=True)
 for f in s['files']:
  assert f['name'] in ('db.sqlite','db.sqlite-wal')
  raw=gzip.decompress((fixtures/(f['sha']+'.gz')).read_bytes())
  assert len(raw)==f['size'] and hashlib.sha256(raw).hexdigest()==f['sha']
  dest=out/f['name']
  if dest.exists():assert dest.read_bytes()==raw
  else:dest.write_bytes(raw)
