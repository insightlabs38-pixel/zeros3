import pathlib,hashlib,json,numpy as np,zarr
p=pathlib.Path(__file__).parent; f=json.loads((p/'fixture.json').read_text())
for root in sorted(p.glob('native-*')):
 if not root.is_dir():continue
 g=zarr.open_group(str(root),mode='r',zarr_format=2)
 for name,r in f['arrays'].items():
  v=np.asarray(g[name][...]);b=np.ascontiguousarray(v,dtype=v.dtype.newbyteorder('<')).tobytes()
  assert hashlib.sha256(b).hexdigest()==r['updated_sha256'],(root,name)
 for x in f['files']:
  if pathlib.Path(x['path']).name.startswith('.'):assert hashlib.sha256((root/x['path']).read_bytes()).hexdigest()==x['sha256']
 print(root.name,'all 16 arrays externally exact, original consolidated metadata exact')
