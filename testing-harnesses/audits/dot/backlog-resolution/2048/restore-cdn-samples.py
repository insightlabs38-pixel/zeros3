import pathlib,json,gzip,hashlib
d=pathlib.Path(__file__).resolve().parent
for r in json.loads((d/'cdn-sample-receipts.json').read_text()):
 p=d/r['file']
 if not p.exists():
  q=p.with_suffix(p.suffix+'.gz')
  with gzip.open(q,'rb') as f:raw=f.read()
  assert hashlib.sha256(raw).hexdigest()==r['sha256']
  p.write_bytes(raw)
 else:assert hashlib.sha256(p.read_bytes()).hexdigest()==r['sha256']
