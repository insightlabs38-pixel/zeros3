import pathlib,json,hashlib,numpy as np,zarr
p=pathlib.Path(__file__).parent;f=json.loads((p/'fixture.json').read_text())
for root in sorted(p.glob('native-*')):
 if not root.is_dir():continue
 fmt=root.name.split('-')[1];g=zarr.open_group(str(root),mode='r',zarr_format=int(fmt[1]))
 n=0
 for key,q in f['arrays'].items():
  if not key.startswith(fmt+'/'):continue
  a=g[key.split('/',1)[1]];v=np.ascontiguousarray(a[...],dtype=a.dtype.newbyteorder('<'));assert v.nbytes==q['bytes'] and hashlib.sha256(v.tobytes()).hexdigest()==q['updated_sha256'];n+=1
 for x in f['files']:
  if x['path'].startswith(fmt+'/') and (pathlib.Path(x['path']).name.startswith('.') or pathlib.Path(x['path']).name=='zarr.json'):
   assert hashlib.sha256((root/x['path'].split('/',1)[1]).read_bytes()).hexdigest()==x['sha256']
 print(root.name,n,'external exact arrays and metadata')
