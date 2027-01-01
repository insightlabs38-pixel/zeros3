import hashlib,json,pathlib,shutil,sys
root=pathlib.Path(__file__).resolve().parents[2];out=pathlib.Path(sys.argv[1]);out.mkdir()
orig=json.loads((root/'studies/5292/out/originals.json').read_bytes())
prod=json.loads((root/'studies/5292/out/produced.json').read_bytes())['files']
for rows,src in [(orig,pathlib.Path('/tmp/zs-netcdf5292-originals')),(prod,pathlib.Path('/tmp/zs-netcdf5292-produced'))]:
 for r in rows:
  if not r['magic'].startswith('434446'):continue
  p=src/r['name'];b=p.read_bytes();assert len(b)==r['length'] and hashlib.sha256(b).hexdigest()==r['sha256'],r['name']
  (out/r['name']).write_bytes(b)
print('exact files',len(list(out.iterdir())))
assert len(list(out.iterdir()))==26
