from pathlib import Path
import json,hashlib,numpy as np,zarr
d=Path(__file__).parent;fixture=json.loads((d.parent/'2104'/'fixture.json').read_text())
for root in sorted(d.glob('native-*')):
 if not root.is_dir():continue
 g=zarr.open_group(str(root),mode='r',zarr_format=2);assert set(n for n,_ in g.arrays())==set(fixture['arrays'])
 for name,want in fixture['arrays'].items():
  a=g[name];v=a[...];raw=np.ascontiguousarray(v,dtype=v.dtype.newbyteorder('<')).tobytes()
  assert list(a.shape)==want['shape'] and len(raw)==want['bytes'] and hashlib.sha256(raw).hexdigest()==want['sha256']
 print(root.name,'all four external arrays exact')
