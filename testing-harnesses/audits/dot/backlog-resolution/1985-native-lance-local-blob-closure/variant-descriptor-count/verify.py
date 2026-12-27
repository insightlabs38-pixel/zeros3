import pathlib,json,lance,hashlib
base=pathlib.Path('/tmp/zs-resume/studies/1983')
r=json.loads((base/'data/producer-receipts.json').read_text())['snapshots'];truth={x['id']:(x['bytes'],x['sha256'])for v in r for x in v['rows']}
out=pathlib.Path(__file__).parent.parent/'out/extracted'
def scan(ds):
 rows=[]
 for x in ds.scanner(columns=['id','tag'],with_row_id=True,with_row_address=True).to_table().to_pylist():
  v=ds.take_blobs('blob',addresses=[x['_rowaddr']])[0]
  if v is None:b=None
  else:
   try:b=v.read()
   finally:v.close()
  pair=(len(b) if b is not None else None,hashlib.sha256(b).hexdigest() if b is not None else None)
  assert pair==truth[x['id']];rows.append((x['id'],x['tag'],x['_rowid'],pair))
 return sorted(rows)
for p in sorted(out.iterdir()):
 v=int(p.name[1:]);a=scan(lance.dataset(str(p),version=v));b=scan(lance.dataset(str(base/'data/table'),version=v));assert a==b;print(v,len(a))
assert len(list(out.iterdir()))==3
print("three native physical Blob v2 selected trees independently replay live exact rows and payloads")
